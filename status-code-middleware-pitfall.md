# 踩坑记录：中间件里记录 HTTP 状态码

> 场景：`httpserver` 项目，`LoggingMiddleware` 想在请求结束后打印响应状态码。
> 现象：创建 todo 返回 `{"id":1,...}` 后紧跟 `internal server error`，请求一直报错。

## 结论先行

- `http.Request.Response` 只在**客户端**场景（记录重定向响应）才有值，服务端接收请求时它恒为 `nil`。
- 服务端要拿到"本次响应"的状态码，**不能**读 `r.Response`，必须用一个自定义类型**包装 `ResponseWriter`**，在 `WriteHeader` / `Write` 里偷记状态码。

## 错误写法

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

### 为什么现象是 "JSON 后面跟 internal server error"

1. handler 正常写完 `{"id":1,...}` 响应体；
2. 日志逻辑读取 `r.Response.StatusCode` → **空指针解引用 → panic**；
3. panic 向上抛给最外层 `RecoverMiddleware`，被 `recover()` 捕获；
4. `RecoverMiddleware` 调用 `http.Error(w, "internal server error", ...)`，但响应头早已写出，这段文字只能**追加**在 JSON 后面。

## 正确写法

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

## 原理拆解

### 1. 为什么 `r.Response` 是 nil

`http.Request.Response` 的官方注释：

> `Response` is the redirect response which caused this request to be created.
> This field is only populated during client redirects.

即：这个字段只在**客户端发起请求、经历重定向**时才有值。服务端收到的是别人发来的请求，所以 `r.Response` 恒为 `nil`，取 `.StatusCode` 必然空指针。

### 2. 为什么标准库不让你读状态码

`http.ResponseWriter` 接口（简化）：

```go
type ResponseWriter interface {
	Header() Header
	Write([]byte) (int, error)
	WriteHeader(statusCode int)
}
```

三个方法全是**写**操作，没有任何读方法。状态码是 handler 通过 `WriteHeader` 主动写出去的，标准库写完后**不给你留回执**。

### 3. 包装一层为什么就能拿到

自定义 `statusRecorder` 实现了同样的接口，把真实 `w` 藏在内嵌字段里。下游 handler 拿到的其实是 `statusRecorder`（它无感知，接口长得一样），所以：

- handler 调 `WriteHeader(code)` → 必经 `statusRecorder.WriteHeader` → 先记 `statusCode`，再转发给真实 writer；
- handler 调 `Write(body)` → 必经 `statusRecorder.Write` → 兜底记 200（若还没显式设过码），再转发。

等 `next.ServeHTTP` 返回后，读自己存的 `rec.statusCode` 即可。

### 4. 为什么 `Write` 里要补 200

很多 handler（如本项目 `server.go` 里的 `w.Write(data)`）**从不显式调用 `WriteHeader`**。此时状态码由标准库在第一次 `Write` 时**隐式补 200**。若只在 `WriteHeader` 里记录，这类请求的 `statusCode` 会一直是 0。因此 `Write` 里需要兜底。

### 5. 为什么日志必须写在 `next.ServeHTTP` 之后

状态码在 handler 执行前**不存在**——handler 可能到最后一行才决定 200 还是 500。必须等 handler 跑完、所有 `Write`/`WriteHeader` 尘埃落定，才能读最终码。

## 补充：middleware 的洋葱执行顺序

`Chain(handler, RecoverMiddleware, LoggingMiddleware, ...)` 会从最后一个中间件往前包，所以最外层是 `RecoverMiddleware`，其次是 `LoggingMiddleware`，最后才到业务 handler。

这也解释了为什么 panic 能一路传到 `RecoverMiddleware` 被捕获——因为 `LoggingMiddleware` 是包在它**里面**的。

---

*这套「包装 ResponseWriter 记录状态码」的做法，是 Web 框架里 `ResponseRecorder` / 日志中间件的标准实现，并非本项目特有。*
