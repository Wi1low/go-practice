# Go 问题合集（踩坑记录）

> 记录 go-practice 练习过程中踩过的坑。每个问题按「现象 → 结论 → 错误写法 → 正确写法 → 原理」展开。

## 目录

1. [fileproc：任务"跑完"却没有结果](#1-fileproc任务跑完却没有结果)
2. [httpserver：中间件里记录 HTTP 状态码](#2-httpserver中间件里记录-http-状态码)
3. [exp：递归下降解析器的连环坑](#3-exp递归下降解析器的连环坑)

---

## 1. fileproc：任务"跑完"却没有结果

> 场景：`cmd/fileproc` 用自实现的 `errgroup` 并发遍历目录，统计行数、计算哈希。
> 现象：运行时打印一堆 debug 日志，最后只输出一行 `read .: Incorrect function.`，**一个有效结果都没出来**，看起来像"任务一直完不成"。

### 结论先行

- `filepath.WalkDir` 回调里，`d.IsDir()` 分支只做了排除目录的判断，**没有 `return nil` 跳出**，导致目录（含根目录 `.`）也被当成文件塞进任务。
- `os.ReadFile(目录)` 在 Windows 上直接报错（`read .: Incorrect function.`）。
- 自实现的 `errgroup.Go` 一收到非 nil error 就 `cancelFn(err)` 取消共享 context；而 `WalkDir` 第一个遍历到的就是根目录 `.`，它的读错误立刻取消一切，**后续所有文件在 `select` 里命中 `ctx.Done()` 空转退出**。

两个 bug 叠加：程序不是卡死，而是"跑完了但什么都没处理"。

### 错误写法

```go
// fileproc/process.go
err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
    if err != nil {
        return err
    }
    if d.IsDir() {
        for _, ed := range p.excludeDirs {
            if ed == d.Name() {
                return fs.SkipDir
            }
        }
        // ❌ 这里没有 return，非排除目录会继续往下走，被当成文件处理
    } else {
        for _, e := range p.excludeExts {
            if strings.HasSuffix(d.Name(), e) {
                return nil
            }
        }
    }
    p.eg.Go(func() error {
        for _, task := range p.tasks {
            select {
            case <-ctx.Done():
                return ctx.Err() // ❌ 被取消后所有文件在这里空转退出
            default:
                info, _ := d.Info()
                result, err := task.Process(path, info) // ← 目录在这里 os.ReadFile 报错
                if err != nil {
                    return err
                }
                p.appendResult(result)
            }
        }
        return nil
    })
    return nil
})
```

```go
// fileproc/errgroup/errgroup.go
go func() {
    defer func() { /* release sem + wg.Done */ }()
    if err := f(); err != nil {
        g.once.Do(func() {
            g.err = err
            if g.cancelFn != nil {
                g.cancelFn(err) // ❌ 第一个 error 就取消整个 context
            }
        })
    }
}()
```

### 正确写法

```go
if d.IsDir() {
    for _, ed := range p.excludeDirs {
        if ed == d.Name() {
            return fs.SkipDir
        }
    }
    return nil // ✅ 目录只负责遍历，不参与处理，否则 os.ReadFile(目录) 会报错
}
```

### 原理拆解

1. **`WalkDir` 是深度优先、回调驱动的**：每个节点（文件或目录）都会触发一次回调，目录本身也是"节点"。若想让某个目录只是"入口"而非"处理对象"，必须在处理前 `return nil`（或 `return fs.SkipDir` 跳过整棵子树）。
2. **errgroup 的"fail-fast"语义**：errgroup 设计目标就是"任一任务失败，取消其余任务"。所以任何 `return err` 都会级联取消，不适合"逐文件收集错误、继续处理"的场景。

### 遗留问题（尚未修复，继续踩坑）

1. **单个文件的错误仍会干掉全部任务**。`Result` 里特意留了 `Err` 字段，`LineCountTask/HashTask` 也写了 `result.Err = err`，说明本意是"按文件收集错误、不中断整体"。但代码里错误既塞进 `result.Err` 又 `return err`：

   ```go
   if err != nil {
       result.Err = err
       return result, err // ❌ 这个 err 会触发 errgroup 取消
   }
   ```

   正确做法：`return result, nil`，错误只放 `result.Err`，`ctx.Done()` 只响应外部主动 cancel。否则只要遇到一个二进制文件（`IsBinaryFile` 命中）或无权限文件，又会复现"全盘空转"。

2. **`LineCountTask` 用值接收器却自增字段**：

   ```go
   func (lct LineCountTask) Process(...) (Result, error) {
       lct.lines++ // ❌ 作用在副本上，原对象字段不变
   }
   ```

   当前恰好是"每文件独立计数"所以结果正确，但语义误导。若想统计**所有文件总行数**，需改成指针接收器 `*LineCountTask` 并加锁（多 goroutine 并发写）；若按文件计数，应把字段换成局部变量，别在值接收器上 `++`。

3. **调试输出未清理**：`process.go` 的 `fmt.Println("process go func file name: ", path)`，以及 `task.go` 里的 `prev read` / `after read`。

---

## 2. httpserver：中间件里记录 HTTP 状态码

> 场景：`httpserver` 项目，`LoggingMiddleware` 想在请求结束后打印响应状态码。
> 现象：创建 todo 返回 `{"id":1,...}` 后紧跟 `internal server error`，请求一直报错。

### 结论先行

- `http.Request.Response` 只在**客户端**场景（记录重定向响应）才有值，服务端接收请求时它恒为 `nil`。
- 服务端要拿到"本次响应"的状态码，**不能**读 `r.Response`，必须用一个自定义类型**包装 `ResponseWriter`**，在 `WriteHeader` / `Write` 里偷记状态码。

### 错误写法

```go
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)

		code := r.Response.StatusCode // ❌ 服务端 r.Response == nil，空指针 panic
		fmt.Printf("%v %s %s %d %v\n", start, r.Method, r.URL.Path, code, time.Since(start))
	})
}
```

#### 为什么现象是 "JSON 后面跟 internal server error"

1. handler 正常写完 `{"id":1,...}` 响应体；
2. 日志逻辑读取 `r.Response.StatusCode` → **空指针解引用 → panic**；
3. panic 向上抛给最外层 `RecoverMiddleware`，被 `recover()` 捕获；
4. `RecoverMiddleware` 调用 `http.Error(w, "internal server error", ...)`，但响应头早已写出，这段文字只能**追加**在 JSON 后面。

### 正确写法

```go
type statusRecorder struct {
	http.ResponseWriter // 内嵌真实 writer，自动获得转发能力
	statusCode int      // 自己多存一份状态码
}

func (s *statusRecorder) WriteHeader(code int) {
	s.statusCode = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.statusCode == 0 { // 没人调过 WriteHeader，说明是隐式的 200
		s.statusCode = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r) // 把包装后的 rec 传给下游

		fmt.Printf("%v %s %s %d %v\n", start, r.Method, r.URL.Path, rec.statusCode, time.Since(start))
	})
}
```

### 原理拆解

#### 1. 为什么 `r.Response` 是 nil

`http.Request.Response` 的官方注释：

> `Response` is the redirect response which caused this request to be created.
> This field is only populated during client redirects.

即：这个字段只在**客户端发起请求、经历重定向**时才有值。服务端收到的是别人发来的请求，所以 `r.Response` 恒为 `nil`，取 `.StatusCode` 必然空指针。

#### 2. 为什么标准库不让你读状态码

`http.ResponseWriter` 接口（简化）：

```go
type ResponseWriter interface {
	Header() Header
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}
```

三个方法全是**写**操作，没有任何读方法。状态码是 handler 通过 `WriteHeader` 主动写出去的，标准库写完后**不给你留回执**。

#### 3. 包装一层为什么就能拿到

自定义 `statusRecorder` 实现了同样的接口，把真实 `w` 藏在内嵌字段里。下游 handler 拿到的其实是 `statusRecorder`（它无感知，接口长得一样），所以：

- handler 调 `WriteHeader(code)` → 必经 `statusRecorder.WriteHeader` → 先记 `statusCode`，再转发给真实 writer；
- handler 调 `Write(body)` → 必经 `statusRecorder.Write` → 兜底记 200（若还没显式设过码），再转发。

等 `next.ServeHTTP` 返回后，读自己存的 `rec.statusCode` 即可。

#### 4. 为什么 `Write` 里要补 200

很多 handler（如本项目 `server.go` 里的 `w.Write(data)`）**从不显式调用 `WriteHeader`**。此时状态码由标准库在第一次 `Write` 时**隐式补 200**。若只在 `WriteHeader` 里记录，这类请求的 `statusCode` 会一直是 0。因此 `Write` 里需要兜底。

#### 5. 为什么日志必须写在 `next.ServeHTTP` 之后

状态码在 handler 执行前**不存在**——handler 可能到最后一行才决定 200 还是 500。必须等 handler 跑完、所有 `Write`/`WriteHeader` 尘埃落定，才能读最终码。

### 补充：middleware 的洋葱执行顺序

`Chain(handler, RecoverMiddleware, LoggingMiddleware, ...)` 会从最后一个中间件往前包，所以最外层是 `RecoverMiddleware`，其次是 `LoggingMiddleware`，最后才到业务 handler。

这也解释了为什么 panic 能一路传到 `RecoverMiddleware` 被捕获——因为 `LoggingMiddleware` 是包在它**里面**的。

---

*这套「包装 ResponseWriter 记录状态码」的做法，是 Web 框架里 `ResponseRecorder` / 日志中间件的标准实现，并非本项目特有。*

---

## 3. exp：递归下降解析器的连环坑

> 场景：`exp` 包 —— 一个表达式计算器，流程是 `Tokenize`（词法）→ `Parser`（递归下降语法分析）→ `AST.eval`（求值）。
> 现象：最基础的 `1 + 2 * 3` 都过不了，先后经历三个阶段：先是 `unsupported BNF` + 空指针 panic，再是越界 panic，最后是"结果算错"（`1 + 2 * 3` 算出 `1`）。

### 结论先行

- 递归下降解析器只有两个动作：`peek()`（只看不动）和 `advance()`（边看边动）。**两者错位、或重复消费 token，是几乎所有 parser bug 的源头**。
- 优先级由**函数调用层级**表达：`parseExpr` 循环 `+/-`（最低）、`parseTerm` 循环 `* / %`（中）、`parseFactor` 处理数字/括号/一元负号（最高）。层级对了，优先级才正确。
- 循环里若用中间变量缓存"当前 token"，必须在**每轮重新取值**，否则循环条件不会前进。
- 测试要用 `require`（失败即停）而非 `assert`（失败继续），否则 nil 指针 panic 会盖住真正的错误。

### 核心概念：peek 与 advance

```go
func (p *Parser) advance() Token { // 返回当前 token，然后 pos++
	token := p.tokens[p.pos]
	p.pos++
	return token
}
func (p *Parser) peek() Token {    // 只看当前 token，pos 不动
	return p.tokens[p.pos]
}
```

规则只有一条：**所有"消费 token"的动作，必须且只能通过 `advance()` 发生**。`peek()` 永远不移动 `pos`。

### 第一层坑：parser 结构错误 → `unsupported BNF` + 空指针 panic

1. **`peek()` 写成 `p.tokens[p.pos+1]`**：和 `advance()` 错位一格，`peek` 看到的总是"下一个还没消费的"。
2. **`parseFactor` 三个 case 重复 `advance()`**：函数开头已经 `token := p.advance()` 消费了一个，`TokenNumber`/`TokenLParen`/`TokenMinus` 里又各自 `p.advance()`，把下一个 token 也吞了。
3. **`parseExpr`/`parseTerm` 没实现 `*` 循环**：注释 BNF 是 `expr := term (('+'|'-') term)*`，代码却只处理一个运算符、且 `switch` 兜底 `return nil, nil`，把"没有更多运算符"和"语法错误"混为一谈。
4. **`/` 分支复制粘贴错误**：`case TokenSlash` 里写的是 `Op: TokenStar`。
5. **不校验输入消费完**：`Parse` 不检查 `pos` 是否到 `TokenEOF`。
6. **右括号用字符串比较**：`token.Value != ")"` 应为 `token.Type != TokenRParen`。

这些叠加的效果：`1 + 2 * 3` 直接返回 `unsupported BNF`；而测试用 `assert.NoError`（失败不中止），接着对 `nil` 的 `ast` 调 `ast.eval()` → 空指针 panic。

### 第二层坑：循环变量只取一次 → 越界 panic

修完第一层后，`parseTerm` 写成了：

```go
ppt := p.peek().Type            // ❌ 只取了一次
for ppt == TokenStar || ... {
	op := p.advance()           // pos 前进，但 ppt 没跟着更新
	...
}
```

`ppt` 在循环外只取一次，循环体内 `advance()` 一直前进而 `ppt` 不变 → 死循环一路吃到数组越界。

正确写法：条件里直接 `p.peek()`，每轮重新看当前位置：

```go
for p.peek().Type == TokenStar || p.peek().Type == TokenSlash || p.peek().Type == TokenPercent {
	op := p.advance()
	right, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	left = BinaryOpNode{Left: left, Op: op.Type, Right: right}
}
```

### 第三层坑：求值 eval 缺分支 + 吞错误 → 结果算错（这次 bug 在 ast.go，不在 parser）

parser 修好后，`1 + 2 * 3` 结果竟是 `1`，`(1 + 2) * 3` 报 `unsupported operation`。问题在 `ast.go` 的 `BinaryOpNode.eval`：

1. **`switch` 里没有 `case TokenStar`**：乘法直接落到 `default` 报 "unsupported operation"。
2. **`l, _ :=` / `r, _ :=` 丢弃 error**：右子树 `2 * 3` 报错返回 `(0, err)`，外层却把 err 丢掉、`r` 变 0，于是 `1 + 0 = 1` —— 错误被静默吞掉，算出错误结果。

正确写法（`ast.go`）：

```go
func (bn BinaryOpNode) eval() (float64, error) {
	l, err := bn.Left.eval()
	if err != nil {
		return 0, err
	}
	r, err := bn.Right.eval()
	if err != nil {
		return 0, err
	}
	switch bn.Op {
	case TokenPlus:
		return l + r, nil
	case TokenMinus:
		return l - r, nil
	case TokenStar:
		return l * r, nil
	case TokenSlash:
		if r == 0 {
			return 0, &EvalError{Msg: "division by zero"}
		}
		return l / r, nil
	case TokenPercent:
		// ... 原 mod 逻辑
	default:
		return 0, &EvalError{Msg: "unsupported operation"}
	}
}
```

### 测试的坑

1. **`assert.NoError` 不中止**：Parse 失败时 `ast` 是 nil，后续 `ast.eval()` 空指针 panic。凡是"后面还要用返回值"的检查，都要用 `require.NoError`（或手动 `t.Fatal`）。
2. **eval 结果被丢弃**：`ast.eval()` 只调用不断言，等于没测。应断言 `1 + 2 * 3 == 7`。
3. **`TestBad` 逻辑写反**：坏表达式却用 `assert.NoError` 断言"没有错误"，还拿 `error` 和 `float64` 比对。正确做法是 `require.Error`，且不要 eval。
4. **用例分类错误**：`7 % -3` 其实是**合法**表达式（一元负号在 BNF 里合法），不该放进"应该报错"的用例。

### 核心教训

- parser bug 排查顺序：先确认 `peek`/`advance` 语义一致，再确认没有重复消费，最后确认循环在推进。
- 优先级是"递归层级"的副产品，不是靠 switch 顺序实现的。
- **错误一旦被 `_` 吞掉，bug 就会变成"结果算错"这种更难查的形态**——宁可让错误向上传播，也不要静默兜底。
- 测试要用 `require`，且用例要分清楚"合法表达式（断言结果）"和"非法表达式（断言报错）"两类，别混在一起。
