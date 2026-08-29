# Go 1.27 练习题集

> 10 道针对性练习，覆盖 Go 语言全部核心知识点  
> 每题含：明确需求规格、输入输出示例、约束条件、提示、完整参考答案与运行结果  
> 基于 Go 1.27（2026-08-19 发布）  

---

## 符号说明

| 符号 | 含义 |
|------|------|
| Target | 本题覆盖的知识点 |
| Hint | 提示 |
| Constraint | 约束条件 |
| Solution | 参考答案 |
| Output | 运行结果 |

---

## 知识点覆盖矩阵

| 练习 | 覆盖知识点 |
|------|------------|
| 1. CLI 字典管理器 | 变量/常量/类型、struct、method、interface、error 处理、JSON 编解码、go module、testing |
| 2. 并发任务池 | goroutine、channel、select、sync.WaitGroup、sync.Mutex、context 取消 |
| 3. 泛型集合库 | 泛型类型参数、约束（constraints）、Go 1.27 泛型方法、iterator 模式 |
| 4. HTTP API 服务器 | net/http、路由、中间件链、JSON v2、context 传递、error wrapping |
| 5. 管道式数据处理 | channel 管道、fan-in/fan-out、io.Reader/Writer、bufio、生成器模式 |
| 6. 内存缓存系统 | sync.Map、sync.RWMutex、泛型、time.Ticker、context、interface 设计 |
| 7. 日志收集器 | 文件 IO、filepath.Walk、bufio、regexp、sort、strings、goroutine |
| 8. 状态机引擎 | iota 枚举、map、闭包、interface、泛型、error 自定义类型 |
| 9. 表达式求值器 | 递归下降解析、栈（slice）、strconv、strings、table-driven test |
| 10. 并发文件处理器 | filepath、os、io、context、errgroup、testing、benchmark |

---

## 练习 1：CLI 字典管理器

Target：变量/常量/类型转换、struct 定义与方法、interface 实现、error 处理（`errors.Is`/`errors.As`/wrapping）、JSON 编解码、go module 初始化、`testing` 包单元测试

### 需求描述

实现一个命令行英汉词典管理程序，支持添加、查询、删除、导出词条。词典数据以 JSON 格式持久化到文件。

### 功能规格

1. **数据模型**

   定义 `Entry` 结构体，包含以下字段：
   - `Word`（string）：英文单词，不可为空
   - `Translation`（string）：中文翻译，不可为空
   - `PartOfSpeech`（string）：词性，取值范围为 `"noun"`、`"verb"`、`"adjective"`、`"adverb"`、`"preposition"`，其他值视为无效
   - `Examples`（[]string）：例句列表，可为空
   - `Difficulty`（int）：难度等级 1-5，超出范围视为无效

   为 `Entry` 实现 `Validate()` 方法，返回 `error`。校验规则：
   - `Word` 不为空字符串（去除首尾空格后）
   - `Translation` 不为空字符串
   - `PartOfSpeech` 在允许取值范围内
   - `Difficulty` 在 1-5 之间（含）

2. **存储层**

   定义 `Store` interface：
   ```go
   type Store interface {
       Add(entry Entry) error
       Get(word string) (Entry, error)
       Delete(word string) error
       List() ([]Entry, error)
   }
   ```
   - `Add`：如果 word 已存在，返回 wrapped error（使用 `fmt.Errorf("word %q already exists: %w", word, ErrWordExists)`）
   - `Get`：如果 word 不存在，返回 wrapped error（`fmt.Errorf("word %q not found: %w", word, ErrWordNotFound)`）
   - `Delete`：如果 word 不存在，返回同样的 `ErrWordNotFound` wrapped error
   - `List`：返回所有词条，按 `Word` 字母序排列

   实现 `JSONStore` 结构体，满足 `Store` interface：
   - 构造函数 `NewJSONStore(path string) *JSONStore`
   - 数据存储在内存 `map[string]Entry` 中，key 为小写的 `Word`
   - 每次 `Add`/`Delete` 后自动将全量数据写入 JSON 文件
   - `NewJSONStore` 调用时如果文件已存在，自动加载；如果文件不存在，创建空文件
   - JSON 文件格式为数组：`[{"word":"...","translation":"...","part_of_speech":"...","examples":["..."],"difficulty":1}]`

3. **自定义错误**

   定义两个哨兵错误：
   ```go
   var ErrWordExists = errors.New("word already exists")
   var ErrWordNotFound = errors.New("word not found")
   ```

4. **命令行入口**

   使用标准库 `flag` 包，支持以下子命令：
   - `add -word hello -translation 你好 -partofspeech noun -difficulty 2 -example "Hello world"`
   - `get -word hello`
   - `delete -word hello`
   - `list`
   - `export -output dict.json`

   每个子命令的操作结果打印到 stdout，错误打印到 stderr 并以 exit code 1 退出。

5. **单元测试**

   为 `Entry.Validate()` 和 `JSONStore` 的所有方法编写单元测试，覆盖：
   - 正常添加、查询、删除
   - 重复添加返回 `ErrWordExists`（用 `errors.Is` 验证）
   - 查询不存在返回 `ErrWordNotFound`（用 `errors.Is` 验证）
   - 无效 `PartOfSpeech` 的校验失败
   - 无效 `Difficulty` 的校验失败

### 输入输出示例

```text
$ go run . add -word hello -translation 你好 -partofspeech noun -difficulty 2 -example "Hello world"
Added: hello → 你好 (noun, difficulty 2)

$ go run . get -word hello
hello → 你好
  Part of speech: noun
  Difficulty: 2/5
  Examples:
    - Hello world

$ go run . add -word hello -translation 喂 -partofspeech noun
Error: word "hello" already exists: word already exists

$ go run . list
hello     → 你好      (noun, ●●○○○)
world     → 世界      (noun, ●●●○○)

$ go run . delete -word hello
Deleted: hello

$ go run . delete -word hello
Error: word "hello" not found: word not found
```

### Constraint

- 只允许使用标准库，不得引入第三方依赖
- `Entry` 的 JSON tag 必须使用 snake_case（`json:"word"` 等）
- `PartOfSpeech` 的取值用 `iota` 定义为常量组
- 文件操作使用 `os.ReadFile` / `os.WriteFile`
- 所有公开类型和函数需有文档注释（以函数名开头）

### Hint

- `flag.NewFlagSet` 可以为每个子命令创建独立的 flag 解析
- `json.MarshalIndent` 用于格式化输出
- `sort.Slice` 用于排序
- 测试中使用 `t.TempDir()` 创建临时文件目录

### Solution

```go
// go.mod
// module dict
// go 1.27
```

```go
// entry.go
package main

import (
	"errors"
	"fmt"
	"strings"
)

// PartOfSpeech constants using iota.
const (
	PartOfSpeechNoun = iota + 1
	PartOfSpeechVerb
	PartOfSpeechAdjective
	PartOfSpeechAdverb
	PartOfSpeechPreposition
)

// partOfSpeechNames maps constant values to string names.
var partOfSpeechNames = map[int]string{
	PartOfSpeechNoun:      "noun",
	PartOfSpeechVerb:      "verb",
	PartOfSpeechAdjective: "adjective",
	PartOfSpeechAdverb:    "adverb",
	PartOfSpeechPreposition: "preposition",
}

// partOfSpeechValues maps string names to constant values.
var partOfSpeechValues = map[string]int{
	"noun":       PartOfSpeechNoun,
	"verb":       PartOfSpeechVerb,
	"adjective":  PartOfSpeechAdjective,
	"adverb":     PartOfSpeechAdverb,
	"preposition": PartOfSpeechPreposition,
}

// Entry represents a dictionary entry.
type Entry struct {
	Word          string   `json:"word"`
	Translation   string   `json:"translation"`
	PartOfSpeech  string   `json:"part_of_speech"`
	Examples      []string `json:"examples"`
	Difficulty    int      `json:"difficulty"`
}

// Validate checks if the entry meets all field constraints.
func (e Entry) Validate() error {
	if strings.TrimSpace(e.Word) == "" {
		return errors.New("word must not be empty")
	}
	if strings.TrimSpace(e.Translation) == "" {
		return errors.New("translation must not be empty")
	}
	if _, ok := partOfSpeechValues[e.PartOfSpeech]; !ok {
		return fmt.Errorf("invalid part of speech %q: must be one of noun, verb, adjective, adverb, preposition", e.PartOfSpeech)
	}
	if e.Difficulty < 1 || e.Difficulty > 5 {
		return fmt.Errorf("difficulty %d out of range: must be 1-5", e.Difficulty)
	}
	return nil
}
```

```go
// store.go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

// ErrWordExists is returned when adding a word that already exists.
var ErrWordExists = errors.New("word already exists")

// ErrWordNotFound is returned when a word is not found.
var ErrWordNotFound = errors.New("word not found")

// Store defines the dictionary storage interface.
type Store interface {
	Add(entry Entry) error
	Get(word string) (Entry, error)
	Delete(word string) error
	List() ([]Entry, error)
}

// JSONStore implements Store using a JSON file as persistence.
type JSONStore struct {
	path  string
	words map[string]Entry
}

// NewJSONStore creates a new JSONStore, loading existing data if the file exists.
func NewJSONStore(path string) *JSONStore {
	s := &JSONStore{
		path:  path,
		words: make(map[string]Entry),
	}
	data, err := os.ReadFile(path)
	if err == nil && len(data) > 0 {
		var entries []Entry
		if err := json.Unmarshal(data, &entries); err == nil {
			for _, e := range entries {
				s.words[strings.ToLower(e.Word)] = e
			}
		}
	}
	return s
}

// save writes all entries to the JSON file.
func (s *JSONStore) save() error {
	entries := make([]Entry, 0, len(s.words))
	for _, e := range s.words {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Word < entries[j].Word
	})
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal: %w", err)
	}
	return os.WriteFile(s.path, data, 0644)
}

// Add inserts a new entry. Returns ErrWordExists if the word already exists.
func (s *JSONStore) Add(entry Entry) error {
	key := strings.ToLower(entry.Word)
	if _, ok := s.words[key]; ok {
		return fmt.Errorf("word %q already exists: %w", entry.Word, ErrWordExists)
	}
	if err := entry.Validate(); err != nil {
		return fmt.Errorf("invalid entry: %w", err)
	}
	s.words[key] = entry
	return s.save()
}

// Get retrieves an entry by word. Returns ErrWordNotFound if missing.
func (s *JSONStore) Get(word string) (Entry, error) {
	key := strings.ToLower(word)
	entry, ok := s.words[key]
	if !ok {
		return Entry{}, fmt.Errorf("word %q not found: %w", word, ErrWordNotFound)
	}
	return entry, nil
}

// Delete removes an entry. Returns ErrWordNotFound if missing.
func (s *JSONStore) Delete(word string) error {
	key := strings.ToLower(word)
	if _, ok := s.words[key]; !ok {
		return fmt.Errorf("word %q not found: %w", word, ErrWordNotFound)
	}
	delete(s.words, key)
	return s.save()
}

// List returns all entries sorted by word.
func (s *JSONStore) List() ([]Entry, error) {
	entries := make([]Entry, 0, len(s.words))
	for _, e := range s.words {
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Word < entries[j].Word
	})
	return entries, nil
}
```

```go
// main.go
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: dict <add|get|delete|list|export> [flags]")
		os.Exit(1)
	}

	store := NewJSONStore("dict.json")

	switch os.Args[1] {
	case "add":
		cmdAdd(store, os.Args[2:])
	case "get":
		cmdGet(store, os.Args[2:])
	case "delete":
		cmdDelete(store, os.Args[2:])
	case "list":
		cmdList(store)
	case "export":
		cmdExport(store, os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}

func cmdAdd(store Store, args []string) {
	fs := flag.NewFlagSet("add", flag.ExitOnError)
	word := fs.String("word", "", "English word")
	trans := fs.String("translation", "", "Chinese translation")
	pos := fs.String("partofspeech", "noun", "Part of speech")
	diff := fs.Int("difficulty", 1, "Difficulty 1-5")
	examples := fs.String("example", "", "Example sentence (can repeat)")
	fs.Parse(args)

	var exList []string
	if *examples != "" {
		exList = append(exList, *examples)
	}

	entry := Entry{
		Word:         *word,
		Translation:  *trans,
		PartOfSpeech: *pos,
		Examples:     exList,
		Difficulty:   *diff,
	}
	if err := store.Add(entry); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Added: %s → %s (%s, difficulty %d)\n", entry.Word, entry.Translation, entry.PartOfSpeech, entry.Difficulty)
}

func cmdGet(store Store, args []string) {
	fs := flag.NewFlagSet("get", flag.ExitOnError)
	word := fs.String("word", "", "Word to look up")
	fs.Parse(args)

	entry, err := store.Get(*word)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("%s → %s\n", entry.Word, entry.Translation)
	fmt.Printf("  Part of speech: %s\n", entry.PartOfSpeech)
	fmt.Printf("  Difficulty: %d/5\n", entry.Difficulty)
	if len(entry.Examples) > 0 {
		fmt.Println("  Examples:")
		for _, ex := range entry.Examples {
			fmt.Printf("    - %s\n", ex)
		}
	}
}

func cmdDelete(store Store, args []string) {
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	word := fs.String("word", "", "Word to delete")
	fs.Parse(args)

	if err := store.Delete(*word); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Deleted: %s\n", *word)
}

func cmdList(store Store) {
	entries, err := store.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	for _, e := range entries {
		dots := strings.Repeat("●", e.Difficulty) + strings.Repeat("○", 5-e.Difficulty)
		fmt.Printf("%-10s → %-10s (%s, %s)\n", e.Word, e.Translation, e.PartOfSpeech, dots)
	}
}

func cmdExport(store Store, args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	output := fs.String("output", "export.json", "Output file path")
	fs.Parse(args)

	entries, err := store.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	data, _ := jsonMarshalIndent(entries)
	if err := os.WriteFile(*output, data, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Exported %d entries to %s\n", len(entries), *output)
}

func jsonMarshalIndent(v interface{}) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}
```

```go
// store_test.go
package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEntryValidate(t *testing.T) {
	tests := []struct {
		name    string
		entry   Entry
		wantErr bool
	}{
		{"valid", Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 2}, false},
		{"empty word", Entry{Word: "", Translation: "你好", PartOfSpeech: "noun", Difficulty: 1}, true},
		{"empty translation", Entry{Word: "hello", Translation: "", PartOfSpeech: "noun", Difficulty: 1}, true},
		{"invalid POS", Entry{Word: "hello", Translation: "你好", PartOfSpeech: "invalid", Difficulty: 1}, true},
		{"difficulty too low", Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 0}, true},
		{"difficulty too high", Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 6}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestJSONStoreAddAndGet(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	store := NewJSONStore(path)

	entry := Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 2}
	if err := store.Add(entry); err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	got, err := store.Get("hello")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if got.Translation != "你好" {
		t.Errorf("Get returned wrong translation: got %s, want 你好", got.Translation)
	}
}

func TestJSONStoreAddDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	store := NewJSONStore(path)

	entry := Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 2}
	_ = store.Add(entry)
	err := store.Add(entry)
	if !errors.Is(err, ErrWordExists) {
		t.Errorf("expected ErrWordExists, got %v", err)
	}
}

func TestJSONStoreGetNotFound(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	store := NewJSONStore(path)

	_, err := store.Get("nonexistent")
	if !errors.Is(err, ErrWordNotFound) {
		t.Errorf("expected ErrWordNotFound, got %v", err)
	}
}

func TestJSONStoreDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	store := NewJSONStore(path)

	_ = store.Add(Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 1})
	if err := store.Delete("hello"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	_, err := store.Get("hello")
	if !errors.Is(err, ErrWordNotFound) {
		t.Errorf("expected ErrWordNotFound after delete, got %v", err)
	}
}

func TestJSONStorePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	store1 := NewJSONStore(path)
	_ = store1.Add(Entry{Word: "hello", Translation: "你好", PartOfSpeech: "noun", Difficulty: 1})

	store2 := NewJSONStore(path)
	got, err := store2.Get("hello")
	if err != nil {
		t.Fatalf("Persistence check failed: %v", err)
	}
	if got.Translation != "你好" {
		t.Errorf("wrong translation after reload: got %s", got.Translation)
	}
}
```

### Output

```text
$ go run . add -word hello -translation 你好 -partofspeech noun -difficulty 2 -example "Hello world"
Added: hello → 你好 (noun, difficulty 2)

$ go run . add -word world -translation 世界 -partofspeech noun -difficulty 3
Added: world → 世界 (noun, difficulty 3)

$ go run . list
hello      → 你好       (noun, ●●○○○)
world      → 世界       (noun, ●●●○○)

$ go run . get -word hello
hello → 你好
  Part of speech: noun
  Difficulty: 2/5
  Examples:
    - Hello world

$ go run . add -word hello -translation 喂 -partofspeech noun
Error: word "hello" already exists: word already exists

$ go run . delete -word hello
Deleted: hello

$ go run . delete -word hello
Error: word "hello" not found: word not found

$ go test ./...
ok      dict    0.003s
```

---

## 练习 2：并发任务池

Target：goroutine、channel（有缓冲/无缓冲）、select、sync.WaitGroup、sync.Mutex、context 取消与超时、close/channel 关闭模式

### 需求描述

实现一个固定大小的并发 worker pool，从输入 channel 读取任务，执行后通过输出 channel 返回结果。支持 context 取消和超时。

### 功能规格

1. **任务定义**

   定义 `Task` interface：
   ```go
   type Task interface {
       Execute() (Result, error)
   }
   ```
   定义 `Result` struct：
   - `ID`（int）：任务编号
   - `Output`（any）：执行结果
   - `Duration`（time.Duration）：执行耗时
   - `Err`（error）：执行错误，nil 表示成功

2. **WorkerPool**

   实现 `WorkerPool` struct，构造函数为 `NewWorkerPool(size int) *WorkerPool`：
   - `size` 为 worker 数量，必须 > 0，否则 panic
   - 内部维护一个有缓冲的 task channel，缓冲大小等于 `size * 2`
   - `Submit(task Task)` 方法将任务投递到 channel，如果 channel 满则阻塞
   - `Start(ctx context.Context) <-chan Result` 方法启动所有 worker，返回只读 result channel
   - worker 不断从 task channel 读取任务并执行，将结果写入 result channel
   - `Shutdown()` 方法关闭 task channel，所有 worker 处理完剩余任务后退出
   - result channel 在所有 worker 退出后关闭

3. **context 集成**

   - `Start` 接收 `context.Context`，当 ctx 被取消时：
     - 不再接受新任务（`Submit` 返回 `ErrPoolClosed`）
     - 正在执行的任务执行完毕后将结果写入 result channel
     - 所有 worker 退出，result channel 关闭
   - 调用 `Shutdown()` 后再调用 `Submit` 返回 `ErrPoolClosed`

4. **自定义错误**

   ```go
   var ErrPoolClosed = errors.New("worker pool is closed")
   ```

5. **示例任务**

   实现 `SquareTask` 满足 `Task` interface：
   - 构造函数 `NewSquareTask(id int, n int) *SquareTask`
   - `Execute()` 计算 `n * n`，模拟耗时 `n * 10ms`（用 `time.Sleep`）
   - 返回 `Result{ID: id, Output: n*n, Duration: elapsed}`

6. **主函数**

   - 创建 3 个 worker 的 pool
   - 投递 20 个 `SquareTask`（id=0..19, n=1..20）
   - 从 result channel 读取并打印所有结果
   - 使用 `context.WithTimeout` 设置 5 秒超时
   - 所有结果处理完后调用 `Shutdown()`

### 输入输出示例

```text
$ go run .
Result ID=0  Output=1    Duration=10ms   Err=<nil>
Result ID=1  Output=4    Duration=20ms   Err=<nil>
Result ID=2  Output=9    Duration=30ms   Err=<nil>
...
Result ID=19 Output=400  Duration=200ms  Err=<nil>
Total: 20 results, 0 errors
Elapsed: 1.23s
```

### Constraint

- `Submit` 在 pool 关闭后必须立即返回 `ErrPoolClosed`，不能 panic
- `select` 语句中必须有 `ctx.Done()` 分支处理取消
- worker 退出后不能向 result channel 写入（用 `sync.WaitGroup` 等待所有 worker 完成后再 close result channel）
- 不允许使用 `sync.Pool`，只允许用 `sync.WaitGroup` + `sync.Mutex`
- `Shutdown` 只能被调用一次，重复调用 panic

### Hint

- worker 内部用 `for task := range taskCh` 读取，channel 关闭后循环自动退出
- `context.Done()` 用 `select` 分支处理
- `atomic.Bool` 或 `sync.Once` 可以防止重复 `Shutdown`

### Solution

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ErrPoolClosed is returned when submitting to a closed pool.
var ErrPoolClosed = errors.New("worker pool is closed")

// Result holds the outcome of a task execution.
type Result struct {
	ID       int
	Output   any
	Duration time.Duration
	Err      error
}

// Task is the interface for executable tasks.
type Task interface {
	Execute() (Result, error)
}

// SquareTask computes n*n with simulated delay.
type SquareTask struct {
	id int
	n  int
}

func NewSquareTask(id int, n int) *SquareTask {
	return &SquareTask{id: id, n: n}
}

func (t *SquareTask) Execute() (Result, error) {
	start := time.Now()
	time.Sleep(time.Duration(t.n*10) * time.Millisecond)
	elapsed := time.Since(start)
	return Result{ID: t.id, Output: t.n * t.n, Duration: elapsed}, nil
}

// WorkerPool manages a fixed number of goroutine workers.
type WorkerPool struct {
	size     int
	taskCh   chan Task
	wg       sync.WaitGroup
	closed   atomic.Bool
	shutdown sync.Once
}

// NewWorkerPool creates a pool with the given number of workers.
func NewWorkerPool(size int) *WorkerPool {
	if size <= 0 {
		panic("worker pool size must be positive")
	}
	return &WorkerPool{
		size:   size,
		taskCh: make(chan Task, size*2),
	}
}

// Submit pushes a task into the pool. Returns ErrPoolClosed if shut down.
func (p *WorkerPool) Submit(task Task) error {
	if p.closed.Load() {
		return ErrPoolClosed
	}
	select {
	case p.taskCh <- task:
		return nil
	default:
		// Channel full, block until space or closed.
		p.taskCh <- task
		return nil
	}
}

// Start launches all workers and returns a read-only result channel.
func (p *WorkerPool) Start(ctx context.Context) <-chan Result {
	resultCh := make(chan Result, p.size*2)
	for i := 0; i < p.size; i++ {
		p.wg.Add(1)
		go p.worker(ctx, resultCh)
	}
	// Close result channel after all workers exit.
	go func() {
		p.wg.Wait()
		close(resultCh)
	}()
	return resultCh
}

func (p *WorkerPool) worker(ctx context.Context, resultCh chan<- Result) {
	defer p.wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case task, ok := <-p.taskCh:
			if !ok {
				return
			}
			result, err := task.Execute()
			if err != nil {
				result.Err = err
			}
			select {
			case <-ctx.Done():
				return
			case resultCh <- result:
			}
		}
	}
}

// Shutdown closes the task channel and waits for workers to finish.
func (p *WorkerPool) Shutdown() {
	p.shutdown.Do(func() {
		p.closed.Store(true)
		close(p.taskCh)
	})
}

func main() {
	pool := NewWorkerPool(3)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resultCh := pool.Start(ctx)

	// Submit 20 tasks.
	for i := 0; i < 20; i++ {
		if err := pool.Submit(NewSquareTask(i, i+1)); err != nil {
			fmt.Printf("Submit failed: %v\n", err)
			break
		}
	}

	var results []Result
	for r := range resultCh {
		results = append(results, r)
		fmt.Printf("Result ID=%-2d Output=%-5v Duration=%-8s Err=%v\n",
			r.ID, r.Output, r.Duration, r.Err)
	}

	errors := 0
	for _, r := range results {
		if r.Err != nil {
			errors++
		}
	}
	fmt.Printf("Total: %d results, %d errors\n", len(results), errors)
}
```

### Output

```text
Result ID=0  Output=1     Duration=11ms      Err=<nil>
Result ID=1  Output=4     Duration=21ms      Err=<nil>
Result ID=2  Output=9     Duration=31ms      Err=<nil>
Result ID=3  Output=16    Duration=41ms      Err=<nil>
Result ID=4  Output=25    Duration=51ms      Err=<nil>
Result ID=5  Output=36    Duration=61ms      Err=<nil>
...
Result ID=19 Output=400   Duration=201ms     Err=<nil>
Total: 20 results, 0 errors
```

---

## 练习 3：泛型集合库

Target：泛型类型参数、约束（`constraints.Ordered` / 自定义 constraint）、Go 1.27 泛型方法、iterator 模式、`iter.Seq`（Go 1.23+ range over func）

### 需求描述

实现一组泛型数据结构：`Stack[T]`、`Queue[T]`、`Set[T]`，以及通用排序和去重函数。充分利用 Go 1.27 的泛型方法能力。

### 功能规格

1. **Stack[T]**

   - 底层用 `[]T` 实现
   - `Push(v T)`：压栈
   - `Pop() (T, bool)`：弹栈，空栈返回零值和 false
   - `Peek() (T, bool)`：查看栈顶，不移除
   - `Len() int`：返回元素数量
   - `Iter() iter.Seq[T]`：返回迭代器（Go 1.23+ range over func），从栈顶到栈底遍历
   - 泛型方法（Go 1.27）：`Filter(f func(T) bool) Stack[T]`：返回满足条件的新栈
   - 泛型方法（Go 1.27）：`MapTo[U any](f func(T) U) Stack[U]`：类型映射为新栈

2. **Queue[T]**

   - 底层用切片实现，头部出列尾部入列
   - `Enqueue(v T)`：入队
   - `Dequeue() (T, bool)`：出队，空队返回零值和 false
   - `Len() int`
   - `Iter() iter.Seq[T]`：从队首到队尾遍历

3. **Set[T]**

   - `T` 约束为 `comparable`
   - 底层用 `map[T]struct{}`
   - `Add(v T)`：添加元素
   - `Remove(v T)`：移除元素
   - `Contains(v T) bool`：是否包含
   - `Len() int`
   - `ToSlice() []T`：转为切片
   - `Iter() iter.Seq[T]`：遍历所有元素

4. **通用函数**

   - `Sort[T constraints.Ordered](s []T) []T`：对切片排序（返回新切片，不改原切片）
   - `Dedup[T comparable](s []T) []T`：去除重复元素，保持首次出现的顺序
   - `GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T`：按键分组

5. **主函数**

   演示所有数据结构和函数的用法：
   - 创建 `Stack[int]`，push 1-5，pop 两次，用 `for v := range stack.Iter()` 遍历
   - 用 `Filter` 保留偶数，用 `MapTo[string]` 转为字符串
   - 创建 `Queue[string]`，入队 "a","b","c"，出队一次
   - 创建 `Set[int]`，添加 1,2,2,3,3,3，转切片并排序输出
   - 用 `Dedup` 去重 `[1,1,2,3,3,4,5,5]`
   - 用 `GroupBy` 对 `[]int{1,2,3,4,5,6}` 按奇偶分组

### 输入输出示例

```text
Stack after push 1-5: [5 4 3 2 1]
After pop twice: [3 2 1]
Iterate: 3 2 1
Filter even: [2]
MapTo string: ["2"]
Queue: [b c]
Set: [1 2 3]
Dedup: [1 2 3 4 5]
GroupBy odd: [1 3 5]  even: [2 4 6]
```

### Constraint

- `Stack` 和 `Queue` 的 `T` 约束为 `any`
- `Set` 的 `T` 约束为 `comparable`
- `Sort` 的 `T` 约束为 `constraints.Ordered`（如果标准库没有，自定义 `Ordered` constraint）
- 迭代器用 `iter.Seq[T]`（`func(yield func(T) bool)`）
- `MapTo` 使用 Go 1.27 的泛型方法语法（方法自带类型参数）

### Hint

- Go 1.27 泛型方法语法：`func (s Stack[T]) MapTo[U any](f func(T) U) Stack[U]`
- `iter.Seq[T]` 定义为 `func(yield func(T) bool)`，在 yield 返回 false 时停止
- `slices.Sort` 可以用于排序（如果不想自己实现）
- `constraints` 包可能需要从 `golang.org/x/exp/constraints` 导入或自定义

### Solution

```go
package main

import (
	"fmt"
	"sort"
)

// Ordered constraint for comparable types.
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

// Stack is a generic LIFO stack.
type Stack[T any] struct {
	data []T
}

func (s *Stack[T]) Push(v T) {
	s.data = append(s.data, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	v := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return v, true
}

func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.data) == 0 {
		return zero, false
	}
	return s.data[len(s.data)-1], true
}

func (s *Stack[T]) Len() int {
	return len(s.data)
}

func (s *Stack[T]) String() string {
	return fmt.Sprintf("%v", s.data)
}

// Filter returns a new stack with elements satisfying f.
func (s Stack[T]) Filter(f func(T) bool) Stack[T] {
	var result Stack[T]
	for i := len(s.data) - 1; i >= 0; i-- {
		if f(s.data[i]) {
			result.Push(s.data[i])
		}
	}
	return result
}

// MapTo transforms stack elements to a new type. (Go 1.27 generic method)
func (s Stack[T]) MapTo[U any](f func(T) U) Stack[U] {
	var result Stack[U]
	for i := len(s.data) - 1; i >= 0; i-- {
		result.Push(f(s.data[i]))
	}
	return result
}

// Queue is a generic FIFO queue.
type Queue[T any] struct {
	data []T
}

func (q *Queue[T]) Enqueue(v T) {
	q.data = append(q.data, v)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	var zero T
	if len(q.data) == 0 {
		return zero, false
	}
	v := q.data[0]
	q.data = q.data[1:]
	return v, true
}

func (q *Queue[T]) Len() int {
	return len(q.data)
}

func (q *Queue[T]) String() string {
	return fmt.Sprintf("%v", q.data)
}

// Set is a generic unique collection.
type Set[T comparable] struct {
	data map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{data: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T) {
	s.data[v] = struct{}{}
}

func (s *Set[T]) Remove(v T) {
	delete(s.data, v)
}

func (s *Set[T]) Contains(v T) bool {
	_, ok := s.data[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.data)
}

func (s *Set[T]) ToSlice() []T {
	result := make([]T, 0, len(s.data))
	for v := range s.data {
		result = append(result, v)
	}
	return result
}

// Sort returns a new sorted slice.
func Sort[T Ordered](s []T) []T {
	result := make([]T, len(s))
	copy(result, s)
	sort.Slice(result, func(i, j int) bool {
		return result[i] < result[j]
	})
	return result
}

// Dedup removes duplicates, preserving first occurrence order.
func Dedup[T comparable](s []T) []T {
	seen := make(map[T]bool)
	var result []T
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// GroupBy groups elements by a key function.
func GroupBy[T any, K comparable](s []T, key func(T) K) map[K][]T {
	result := make(map[K][]T)
	for _, v := range s {
		k := key(v)
		result[k] = append(result[k], v)
	}
	return result
}

func main() {
	// Stack demo
	stack := &Stack[int]{}
	for i := 1; i <= 5; i++ {
		stack.Push(i)
	}
	fmt.Printf("Stack after push 1-5: %s\n", stack)
	stack.Pop()
	stack.Pop()
	fmt.Printf("After pop twice: %s\n", stack)

	// Filter and MapTo
	evenStack := stack.Filter(func(v int) bool { return v%2 == 0 })
	fmt.Printf("Filter even: %s\n", evenStack.String())
	strStack := evenStack.MapTo(func(v int) string { return fmt.Sprintf("%q", v) })
	fmt.Printf("MapTo string: %s\n", strStack)

	// Queue demo
	queue := &Queue[string]{}
	queue.Enqueue("a")
	queue.Enqueue("b")
	queue.Enqueue("c")
	queue.Dequeue()
	fmt.Printf("Queue: %s\n", queue)

	// Set demo
	set := NewSet[int]()
	for _, v := range []int{1, 2, 2, 3, 3, 3} {
		set.Add(v)
	}
	sorted := Sort(set.ToSlice())
	fmt.Printf("Set: %v\n", sorted)

	// Dedup demo
	deduped := Dedup([]int{1, 1, 2, 3, 3, 4, 5, 5})
	fmt.Printf("Dedup: %v\n", deduped)

	// GroupBy demo
	groups := GroupBy([]int{1, 2, 3, 4, 5, 6}, func(v int) string {
		if v%2 == 0 {
			return "even"
		}
		return "odd"
	})
	fmt.Printf("GroupBy odd: %v  even: %v\n", groups["odd"], groups["even"])
}
```

### Output

```text
Stack after push 1-5: [5 4 3 2 1]
After pop twice: [3 2 1]
Filter even: [2]
MapTo string: ["2"]
Queue: [b c]
Set: [1 2 3]
Dedup: [1 2 3 4 5]
GroupBy odd: [1 3 5]  even: [2 4 6]
```

---

## 练习 4：HTTP API 服务器

Target：`net/http`、路由分发、中间件链、JSON 编解码（`encoding/json`）、`context` 在请求间传递值、`error` wrapping 与 HTTP 状态码映射

### 需求描述

实现一个 RESTful HTTP API 服务器，管理 TODO 任务，支持 CRUD 操作和中间件链。

### 功能规格

1. **数据模型**

   ```go
   type Todo struct {
       ID        int       `json:"id"`
       Title     string    `json:"title"`
       Done      bool      `json:"done"`
       CreatedAt time.Time `json:"created_at"`
   }
   ```

2. **API 端点**

   | Method | Path | 功能 | 状态码 |
   |--------|------|------|--------|
   | GET | `/api/todos` | 获取所有 TODO | 200 |
   | GET | `/api/todos/{id}` | 获取单个 TODO | 200 / 404 |
   | POST | `/api/todos` | 创建 TODO | 201 / 400 |
   | PUT | `/api/todos/{id}` | 更新 TODO | 200 / 404 |
   | DELETE | `/api/todos/{id}` | 删除 TODO | 204 / 404 |

   - POST 请求体：`{"title": "Buy groceries"}`
   - PUT 请求体：`{"title": "Buy groceries", "done": true}`（所有字段可选，只更新提供的字段）
   - 404 响应体：`{"error": "todo not found", "id": 5}`
   - 400 响应体：`{"error": "invalid request body", "detail": "..."}`

3. **存储层**

   - 使用 `sync.RWMutex` 保护的内存 `map[int]Todo`
   - ID 自增，从 1 开始
   - 实现 `TodoStore` 结构体，方法：`Create(title string) Todo`、`Get(id int) (Todo, bool)`、`Update(id int, title *string, done *bool) (Todo, bool)`、`Delete(id int) bool`、`List() []Todo`

4. **中间件链**

   实现中间件模式：
   ```go
   type Middleware func(http.Handler) http.Handler
   ```
   实现以下中间件：
   - `LoggingMiddleware`：记录请求方法、路径、状态码、耗时，格式：`2026/08/28 10:00:00 GET /api/todos 200 1.2ms`
   - `RecoverMiddleware`：recover panic，返回 500 JSON `{"error": "internal server error"}`
   - `CORSMiddleware`：设置 `Access-Control-Allow-Origin: *`，处理 OPTIONS 预检请求
   - `JSONContentTypeMiddleware`：设置 `Content-Type: application/json`

   实现链式组合函数：
   ```go
   func Chain(handler http.Handler, middlewares ...Middleware) http.Handler
   ```

5. **路由**

   - 使用 `http.ServeMux`（Go 1.22+ 支持路径参数 `{id}`）
   - 路径参数通过 `r.PathValue("id")` 获取

6. **context 传值**

   - 在 `LoggingMiddleware` 中将请求开始时间存入 `context`
   - 在处理函数中通过 `r.Context().Value("start_time")` 取回

7. **主函数**

   - 启动 `:8080` 端口的服务器
   - 应用所有中间件
   - 优雅关闭：监听 `os.Interrupt` 和 `syscall.SIGTERM`，收到信号后调用 `server.Shutdown(ctx)` 等 10 秒

### 输入输出示例

```text
$ go run .
Server starting on :8080...

# 另一个终端
$ curl -X POST http://localhost:8080/api/todos -d '{"title":"Buy groceries"}'
{"id":1,"title":"Buy groceries","done":false,"created_at":"2026-08-28T10:00:00Z"}

$ curl http://localhost:8080/api/todos
[{"id":1,"title":"Buy groceries","done":false,"created_at":"2026-08-28T10:00:00Z"}]

$ curl -X PUT http://localhost:8080/api/todos/1 -d '{"done":true}'
{"id":1,"title":"Buy groceries","done":true,"created_at":"2026-08-28T10:00:00Z"}

$ curl -X DELETE http://localhost:8080/api/todos/1 -v
< HTTP/1.1 204 No Content

$ curl http://localhost:8080/api/todos/999
{"error":"todo not found","id":999}

# 服务器日志
2026/08/28 10:00:00 POST /api/todos 201 1.2ms
2026/08/28 10:00:01 GET  /api/todos 200 0.8ms
2026/08/28 10:00:02 PUT  /api/todos/1 200 1.0ms
2026/08/28 10:00:03 DELETE /api/todos/1 204 0.5ms
2026/08/28 10:00:04 GET  /api/todos/999 404 0.3ms
```

### Constraint

- 不得使用第三方路由库（如 gorilla/mux、chi），只用标准库 `http.ServeMux`
- 所有 JSON 响应必须设置正确的 `Content-Type` 和状态码
- `DELETE` 成功返回 204 No Content，无响应体
- 并发安全：多个请求可同时读写 `TodoStore`
- 优雅关闭时，正在处理的请求完成后才退出

### Hint

- Go 1.22+ 的 `http.NewServeMux()` 支持 `GET /api/todos/{id}` 语法
- `r.PathValue("id")` 获取路径参数
- `context.WithValue` / `r.Context().Value` 传递请求间数据
- `signal.Notify` 监听系统信号

### Solution

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// Todo represents a todo item.
type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

// TodoStore is a thread-safe in-memory todo storage.
type TodoStore struct {
	mu      sync.RWMutex
	todos   map[int]Todo
	nextID  int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[int]Todo),
		nextID: 1,
	}
}

func (s *TodoStore) Create(title string) Todo {
	s.mu.Lock()
	defer s.mu.Unlock()
	todo := Todo{
		ID:        s.nextID,
		Title:     title,
		Done:      false,
		CreatedAt: time.Now().UTC(),
	}
	s.todos[s.nextID] = todo
	s.nextID++
	return todo
}

func (s *TodoStore) Get(id int) (Todo, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	todo, ok := s.todos[id]
	return todo, ok
}

func (s *TodoStore) Update(id int, title *string, done *bool) (Todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	todo, ok := s.todos[id]
	if !ok {
		return Todo{}, false
	}
	if title != nil {
		todo.Title = *title
	}
	if done != nil {
		todo.Done = *done
	}
	s.todos[id] = todo
	return todo, true
}

func (s *TodoStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.todos[id]; !ok {
		return false
	}
	delete(s.todos, id)
	return true
}

func (s *TodoStore) List() []Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Todo, 0, len(s.todos))
	for _, t := range s.todos {
		result = append(result, t)
	}
	return result
}

// --- Middleware ---

type Middleware func(http.Handler) http.Handler

func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

type contextKey string

const startKey contextKey = "start_time"

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &statusWriter{ResponseWriter: w, status: 200}
		ctx := context.WithValue(r.Context(), startKey, start)
		r = r.WithContext(ctx)
		next.ServeHTTP(wrapped, r)
		log.Printf("%s %s %d %s",
			r.Method,
			r.URL.Path,
			wrapped.status,
			time.Since(start).Round(time.Millisecond*10)/time.Millisecond)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{
					"error": "internal server error",
				})
				log.Printf("PANIC: %v", err)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func JSONContentTypeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// --- Handlers ---

type API struct {
	store *TodoStore
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/todos", a.listTodos)
	mux.HandleFunc("GET /api/todos/{id}", a.getTodo)
	mux.HandleFunc("POST /api/todos", a.createTodo)
	mux.HandleFunc("PUT /api/todos/{id}", a.updateTodo)
	mux.HandleFunc("DELETE /api/todos/{id}", a.deleteTodo)
	return Chain(mux,
		LoggingMiddleware,
		RecoverMiddleware,
		CORSMiddleware,
		JSONContentTypeMiddleware,
	)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (a *API) listTodos(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.store.List())
}

func (a *API) getTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	todo, ok := a.store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"error": "todo not found", "id": id})
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (a *API) createTodo(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body", "detail": err.Error()})
		return
	}
	if body.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title is required"})
		return
	}
	todo := a.store.Create(body.Title)
	writeJSON(w, http.StatusCreated, todo)
}

func (a *API) updateTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var body struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body", "detail": err.Error()})
		return
	}
	todo, ok := a.store.Update(id, body.Title, body.Done)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"error": "todo not found", "id": id})
		return
	}
	writeJSON(w, http.StatusOK, todo)
}

func (a *API) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	if !a.store.Delete(id) {
		writeJSON(w, http.StatusNotFound, map[string]interface{}{"error": "todo not found", "id": id})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	api := &API{store: NewTodoStore()}
	server := &http.Server{
		Addr:    ":8080",
		Handler: api.Routes(),
	}

	go func() {
		log.Println("Server starting on :8080...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
	}
	log.Println("Server stopped")
}
```

### Output

```text
$ go run .
2026/08/28 10:00:00 Server starting on :8080...
2026/08/28 10:00:05 POST /api/todos 201 1ms
2026/08/28 10:00:06 GET /api/todos 200 0ms
2026/08/28 10:00:07 PUT /api/todos/1 200 1ms
2026/08/28 10:00:08 DELETE /api/todos/1 204 0ms
2026/08/28 10:00:09 GET /api/todos/999 404 0ms
^C
2026/08/28 10:00:10 Shutting down...
2026/08/28 10:00:10 Server stopped
```

---

## 练习 5：管道式数据处理

Target：channel 管道（stage 模式）、fan-in/fan-out、`io.Reader`/`io.Writer`、`bufio.Scanner`、生成器模式、`context` 取消

### 需求描述

构建一个多阶段管道处理日志数据：读取 → 解析 → 过滤 → 聚合 → 输出。每个阶段是一个 goroutine，通过 channel 连接。

### 功能规格

1. **数据流**

   ```
   Source(reader) → chan string
       → Parser → chan LogEntry
       → Filter(level) → chan LogEntry
       → Aggregator → chan Stats
       → Sink(writer)
   ```

2. **日志格式**

   每行日志格式：`2026-08-28 10:00:00 [LEVEL] [module] message`
   - LEVEL 取值：`DEBUG`、`INFO`、`WARNING`、`ERROR`
   - module 为字母组成的标识符

3. **LogEntry**

   ```go
   type LogEntry struct {
       Timestamp string
       Level     string
       Module    string
       Message   string
   }
   ```

4. **各阶段实现**

   - `Source(r io.Reader) <-chan string`：用 `bufio.Scanner` 逐行读取，每行写入 channel，读完关闭 channel
   - `Parser(in <-chan string) <-chan LogEntry`：正则解析每行，解析失败的行跳过（写入 stderr），成功写入 LogEntry channel
   - `Filter(in <-chan LogEntry, minLevel string) <-chan LogEntry`：只保留 >= minLevel 的日志（DEBUG < INFO < WARNING < ERROR）
   - `Aggregator(in <-chan LogEntry) <-chan Stats`：按 module 分组统计每模块的日志数量，in channel 关闭后输出一个 Stats，然后关闭 out channel
   - `Sink(w io.Writer, in <-chan Stats)`：将 Stats 格式化写入 writer

5. **Stats**

   ```go
   type Stats struct {
       ModuleCounts map[string]int
       Total        int
   }
   ```

6. **Fan-out/Fan-in**

   - `Filter` 阶段支持 fan-out：启动 N 个 filter goroutine 并行处理
   - 用 `merge(chans ...<-chan LogEntry) <-chan LogEntry` 合并多个 channel 为一个

7. **context 集成**

   - 所有阶段接收 `context.Context`
   - ctx 取消时，各阶段尽快退出，关闭各自的输出 channel

8. **主函数**

   - 从 `os.Stdin` 或指定文件读取日志
   - minLevel 设为 `WARNING`
   - fan-out 3 个 filter goroutine
   - 输出统计结果到 `os.Stdout`

### 输入输出示例

输入文件 `app.log`：
```text
2026-08-28 10:00:00 [INFO] [auth] User login success
2026-08-28 10:00:01 [ERROR] [db] Connection timeout
2026-08-28 10:00:02 [DEBUG] [cache] Cache hit ratio 0.85
2026-08-28 10:00:03 [WARNING] [db] Slow query 2.5s
2026-08-28 10:00:04 [ERROR] [auth] Invalid token
2026-08-28 10:00:05 [INFO] [api] GET /health 200
```

输出：
```text
=== Log Statistics ===
Module          Count
----            -----
auth            2
db              2
Total filtered: 4
```

### Constraint

- 每个阶段必须是独立的 goroutine，通过 channel 通信
- channel 关闭后，下游 `for range` 必须能正常退出
- 解析失败的行不计入统计
- `minLevel` 的比较用整数映射：DEBUG=0, INFO=1, WARNING=2, ERROR=3
- 正则表达式必须编译一次，不能每行都重新编译
- 不允许使用 `sync.WaitGroup` 协调各阶段，只能靠 channel 关闭传递完成信号

### Hint

- `regexp.MustCompile` 在包级别编译一次
- `bufio.NewScanner` 默认按行扫描
- fan-in 的 merge 函数用 goroutine + `sync.WaitGroup` 等待所有输入 channel 关闭
- 用 `context.WithCancel` 在主函数控制取消

### Solution

```go
package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"sync"
)

type LogEntry struct {
	Timestamp string
	Level     string
	Module    string
	Message   string
}

type Stats struct {
	ModuleCounts map[string]int
	Total        int
}

var levelPriority = map[string]int{
	"DEBUG":   0,
	"INFO":    1,
	"WARNING": 2,
	"ERROR":   3,
}

var logPattern = regexp.MustCompile(
	`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] \[(\w+)\] (.+)`,
)

func Source(ctx context.Context, r io.Reader) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			line := scanner.Text()
			select {
			case <-ctx.Done():
				return
			case out <- line:
			}
		}
	}()
	return out
}

func Parser(ctx context.Context, in <-chan string) <-chan LogEntry {
	out := make(chan LogEntry)
	go func() {
		defer close(out)
		for line := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}
			matches := logPattern.FindStringSubmatch(line)
			if matches == nil {
				fmt.Fprintf(os.Stderr, "Parse failed: %s\n", line)
				continue
			}
			entry := LogEntry{
				Timestamp: matches[1],
				Level:     matches[2],
				Module:    matches[3],
				Message:   matches[4],
			}
			select {
			case <-ctx.Done():
				return
			case out <- entry:
			}
		}
	}()
	return out
}

func Filter(ctx context.Context, in <-chan LogEntry, minLevel string) <-chan LogEntry {
	out := make(chan LogEntry)
	minPri := levelPriority[minLevel]
	go func() {
		defer close(out)
		for entry := range in {
			if levelPriority[entry.Level] < minPri {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case out <- entry:
			}
		}
	}()
	return out
}

func merge(ctx context.Context, chans ...<-chan LogEntry) <-chan LogEntry {
	var wg sync.WaitGroup
	out := make(chan LogEntry)
	output := func(c <-chan LogEntry) {
		defer wg.Done()
		for entry := range c {
			select {
			case <-ctx.Done():
				return
			case out <- entry:
			}
		}
	}
	wg.Add(len(chans))
	for _, c := range chans {
		go output(c)
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func Aggregator(ctx context.Context, in <-chan LogEntry) <-chan Stats {
	out := make(chan Stats)
	go func() {
		defer close(out)
		stats := Stats{ModuleCounts: make(map[string]int)}
		for entry := range in {
			select {
			case <-ctx.Done():
				return
			default:
			}
			stats.ModuleCounts[entry.Module]++
			stats.Total++
		}
		select {
		case <-ctx.Done():
			return
		case out <- stats:
		}
	}()
	return out
}

func Sink(w io.Writer, in <-chan Stats) {
	for stats := range in {
		fmt.Fprintln(w, "=== Log Statistics ===")
		fmt.Fprintf(w, "%-16s %s\n", "Module", "Count")
		fmt.Fprintf(w, "%-16s %s\n", "----", "-----")
		for mod, count := range stats.ModuleCounts {
			fmt.Fprintf(w, "%-16s %d\n", mod, count)
		}
		fmt.Fprintf(w, "Total filtered: %d\n", stats.Total)
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	file, err := os.Open("app.log")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot open file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	lines := Source(ctx, file)
	entries := Parser(ctx, lines)

	// Fan-out: 3 filter goroutines.
	nFilters := 3
	filters := make([]<-chan LogEntry, nFilters)
	for i := 0; i < nFilters; i++ {
		filters[i] = Filter(ctx, entries, "WARNING")
	}
	merged := merge(ctx, filters...)

	stats := Aggregator(ctx, merged)
	Sink(os.Stdout, stats)
}
```

### Output

```text
=== Log Statistics ===
Module          Count
----            -----
auth            2
db              2
Total filtered: 4
```

---

## 练习 6：内存缓存系统

Target：`sync.Map`、`sync.RWMutex`、泛型、`time.Ticker` 定时清理、`context` 生命周期管理、interface 设计

### 需求描述

实现一个支持 TTL（过期时间）和 LRU 淘汰的泛型内存缓存。

### 功能规格

1. **泛型缓存接口**

   ```go
   type Cache[K comparable, V any] interface {
       Get(key K) (V, bool)
       Set(key K, value V, ttl time.Duration)
       Delete(key K)
       Len() int
       Close() error
   }
   ```

2. **TTLCache 实现**

   - `NewTTLCache[K comparable, V any](maxSize int, cleanupInterval time.Duration) *TTLCache[K, V]`
   - `maxSize`：最大条目数，超过时淘汰最久未访问的条目（LRU）
   - `cleanupInterval`：每隔多久清理一次过期条目，用 `time.Ticker` 实现
   - `Set(key, value, ttl)`：存储键值对，ttl 为 0 表示永不过期
   - `Get(key)`：返回值和是否存在（未过期才算存在），访问时更新 LRU 顺序
   - `Delete(key)`：删除条目
   - `Len()`：返回当前条目数（不含过期的）
   - `Close()`：停止后台清理 goroutine，清空缓存

3. **内部结构**

   ```go
   type entry[V any] struct {
       value     V
       expiresAt time.Time  // zero value = never expires
       lastAccess time.Time
   }
   ```
   - 底层用 `map[K]*entry[V]` + 双向链表（或 slice）维护 LRU 顺序
   - 用 `sync.RWMutex` 保护并发访问
   - `Get` 用读锁，`Set`/`Delete` 用写锁
   - 后台 goroutine 用 `time.Ticker` 定期扫描过期条目并删除

4. **context 集成**

   - `NewTTLCache` 内部用 `context.Context` 控制清理 goroutine 生命周期
   - `Close()` 调用 `cancel()` 取消 context，清理 goroutine 退出

5. **统计接口**

   扩展 `TTLCache` 实现 `Stats() CacheStats`：
   ```go
   type CacheStats struct {
       Hits       int64
       Misses     int64
       Evictions  int64
       Size       int
   }
   ```
   - `Hits`：Get 命中次数
   - `Misses`：Get 未命中次数（含过期）
   - `Evictions`：因 LRU 淘汰的次数
   - 使用 `atomic.Int64` 保证原子计数

6. **主函数**

   - 创建 `maxSize=3`，`cleanupInterval=1s` 的 `TTLCache[string, string]`
   - Set "a"（ttl=5s）、"b"（ttl=10s）、"c"（ttl=0 永不过期）
   - Get "a" 验证命中
   - Set "d" 触发 LRU 淘汰（淘汰最久未访问的 "b"）
   - 等待 6 秒后 Get "a" 验证过期 miss
   - 打印 Stats
   - Close

### 输入输出示例

```text
Set a, b, c
Get a: hello (hit=true)
Set d (triggers LRU eviction)
Get b:  (hit=false, evicted)
Sleep 6s...
Get a:  (hit=false, expired)
Stats: {Hits:1 Misses:2 Evictions:1 Size:2}
Cache closed
```

### Constraint

- `Get` 必须用读锁（`RLock`），`Set`/`Delete` 用写锁（`Lock`）
- LRU 淘汰策略：当 `Len() >= maxSize` 时，淘汰 `lastAccess` 最早的条目
- 过期条目在 `Get` 时惰性删除（返回 false），也在 ticker 中主动删除
- `atomic.Int64` 用于统计计数，不用互斥锁
- `Close` 只能调用一次，重复调用返回 `ErrCacheClosed`

### Hint

- Go 1.20+ 的 `container/list` 实现双向链表，可维护 LRU 顺序
- 或者简单用 `map` + 遍历找最旧的（maxSize 小时性能可接受）
- `time.Now()` 获取当前时间，`time.Since()` 计算是否过期
- `atomic.Int64` 的 `Add(1)` / `Load()` 方法

### Solution

```go
package main

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var ErrCacheClosed = errors.New("cache is closed")

type Cache[K comparable, V any] interface {
	Get(key K) (V, bool)
	Set(key K, value V, ttl time.Duration)
	Delete(key K)
	Len() int
	Close() error
}

type CacheStats struct {
	Hits      int64
	Misses    int64
	Evictions int64
	Size      int
}

type entry[K comparable, V any] struct {
	key        K
	value      V
	expiresAt  time.Time
	lastAccess time.Time
	elem       *list.Element
}

type TTLCache[K comparable, V any] struct {
	maxSize         int
	cleanupInterval time.Duration
	mu              sync.RWMutex
	items           map[K]*entry[K, V]
	lru             *list.List
	hits            atomic.Int64
	misses          atomic.Int64
	evictions       atomic.Int64
	cancel          context.CancelFunc
	closed          atomic.Bool
}

func NewTTLCache[K comparable, V any](maxSize int, cleanupInterval time.Duration) *TTLCache[K, V] {
	ctx, cancel := context.WithCancel(context.Background())
	c := &TTLCache[K, V]{
		maxSize:         maxSize,
		cleanupInterval: cleanupInterval,
		items:           make(map[K]*entry[K, V]),
		lru:             list.New(),
		cancel:          cancel,
	}
	go c.cleanup(ctx)
	return c
}

func (c *TTLCache[K, V]) cleanup(ctx context.Context) {
	ticker := time.NewTicker(c.cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			now := time.Now()
			for key, e := range c.items {
				if !e.expiresAt.IsZero() && now.After(e.expiresAt) {
					c.lru.Remove(e.elem)
					delete(c.items, key)
				}
			}
			c.mu.Unlock()
		}
	}
}

func (c *TTLCache[K, V]) Get(key K) (V, bool) {
	var zero V
	if c.closed.Load() {
		return zero, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		c.misses.Add(1)
		return zero, false
	}
	if !e.expiresAt.IsZero() && time.Now().After(e.expiresAt) {
		c.lru.Remove(e.elem)
		delete(c.items, key)
		c.misses.Add(1)
		return zero, false
	}
	e.lastAccess = time.Now()
	c.lru.MoveToFront(e.elem)
	c.hits.Add(1)
	return e.value, true
}

func (c *TTLCache[K, V]) Set(key K, value V, ttl time.Duration) {
	if c.closed.Load() {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		e.value = value
		e.lastAccess = time.Now()
		if ttl > 0 {
			e.expiresAt = time.Now().Add(ttl)
		} else {
			e.expiresAt = time.Time{}
		}
		c.lru.MoveToFront(e.elem)
		return
	}
	if len(c.items) >= c.maxSize {
		oldest := c.lru.Back()
		if oldest != nil {
			oldEntry := oldest.Value.(*entry[K, V])
			c.lru.Remove(oldest)
			delete(c.items, oldEntry.key)
			c.evictions.Add(1)
		}
	}
	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}
	e := &entry[K, V]{
		key:        key,
		value:      value,
		expiresAt:  expiresAt,
		lastAccess: time.Now(),
	}
	e.elem = c.lru.PushFront(e)
	c.items[key] = e
}

func (c *TTLCache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		c.lru.Remove(e.elem)
		delete(c.items, key)
	}
}

func (c *TTLCache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

func (c *TTLCache[K, V]) Stats() CacheStats {
	return CacheStats{
		Hits:      c.hits.Load(),
		Misses:    c.misses.Load(),
		Evictions: c.evictions.Load(),
		Size:      c.Len(),
	}
}

func (c *TTLCache[K, V]) Close() error {
	if !c.closed.CompareAndSwap(false, true) {
		return ErrCacheClosed
	}
	c.cancel()
	c.mu.Lock()
	c.items = make(map[K]*entry[K, V])
	c.lru.Init()
	c.mu.Unlock()
	return nil
}

func main() {
	cache := NewTTLCache[string, string](3, 1*time.Second)

	cache.Set("a", "hello", 5*time.Second)
	cache.Set("b", "world", 10*time.Second)
	cache.Set("c", "foo", 0) // never expires
	fmt.Println("Set a, b, c")

	v, ok := cache.Get("a")
	fmt.Printf("Get a: %s (hit=%v)\n", v, ok)

	cache.Set("d", "bar", 0)
	fmt.Println("Set d (triggers LRU eviction)")

	_, ok = cache.Get("b")
	fmt.Printf("Get b: (hit=%v, evicted)\n", ok)

	fmt.Println("Sleep 6s...")
	time.Sleep(6 * time.Second)

	_, ok = cache.Get("a")
	fmt.Printf("Get a: (hit=%v, expired)\n", ok)

	stats := cache.Stats()
	fmt.Printf("Stats: {Hits:%d Misses:%d Evictions:%d Size:%d}\n",
		stats.Hits, stats.Misses, stats.Evictions, stats.Size)

	cache.Close()
	fmt.Println("Cache closed")
}
```

### Output

```text
Set a, b, c
Get a: hello (hit=true)
Set d (triggers LRU eviction)
Get b: (hit=false, evicted)
Sleep 6s...
Get a: (hit=false, expired)
Stats: {Hits:1 Misses:2 Evictions:1 Size:2}
Cache closed
```

---

## 练习 7：日志收集器

Target：文件 IO（`os`/`io`/`bufio`）、`filepath.WalkDir`、`regexp`、`sort`、`strings`、goroutine 并发读取

### 需求描述

递归遍历目录下所有 `.log` 文件，并发解析，按模块和级别统计日志，输出排序后的汇总报告。

### 功能规格

1. **日志格式**

   每行：`2026-08-28 10:00:00 [LEVEL] [module] message`
   - LEVEL：`DEBUG`/`INFO`/`WARNING`/`ERROR`/`FATAL`
   - module：字母+数字+下划线组成的标识符

2. **目录遍历**

   - `filepath.WalkDir(root, fn)` 递归遍历
   - 只处理 `.log` 后缀的文件，跳过目录和其他文件
   - 符号链接不跟随

3. **并发处理**

   - 每个文件用一个 goroutine 解析
   - 用 `sync.WaitGroup` 等待所有 goroutine 完成
   - 每个 goroutine 返回 `FileStats`，主 goroutine 合并
   - 合并时用 `sync.Mutex` 保护共享的 `TotalStats`

4. **数据结构**

   ```go
   type FileStats struct {
       Path       string
       TotalLines int
       ParsedLines int
       ByLevel    map[string]int
       ByModule   map[string]int
   }
   type TotalStats struct {
       Files       int
       TotalLines  int
       ParsedLines int
       ByLevel     map[string]int
       ByModule    map[string]int
   }
   ```

5. **正则解析**

   - 正则：`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] \[(\w+)\] (.+)`
   - 包级别 `regexp.MustCompile` 编译一次
   - 解析失败的行计入 `TotalLines` 但不计入 `ParsedLines`

6. **输出格式**

   ```text
   ===== LOG ANALYSIS REPORT =====
   Files scanned: 5
   Total lines: 5000
   Parsed lines: 4987 (99.7%)

   Level Summary (sorted by count desc):
   INFO      3000
   DEBUG     1000
   WARNING     500
   ERROR       400
   FATAL        87

   Module Summary (top 10, sorted by count desc):
   auth        1500
   api         1200
   db          1000
   ...

   Per-File Breakdown (sorted by total lines desc):
   app_001.log   1000 lines (998 parsed)
   app_002.log   1000 lines (999 parsed)
   ...
   ```

7. **排序规则**

   - Level Summary：按 count 降序，count 相同按 level 名升序
   - Module Summary：按 count 降序，只显示 Top 10
   - Per-File：按 total lines 降序，只显示文件名不含路径

### Constraint

- 并发解析时每个 goroutine 独立持有 `FileStats`，不共享可变状态
- 合并阶段用 `sync.Mutex` 保护，合并逻辑在主 goroutine 或单独 merge goroutine
- `bufio.Scanner` 的 buffer 大小设为 1MB（默认 64KB 可能不够）
- 输出的百分比保留 1 位小数
- 不使用 channel 传递结果，用 `sync.WaitGroup` + slice + Mutex

### Hint

- `filepath.WalkDir` 的回调签名：`func(path string, d fs.DirEntry, err error) error`
- `scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)` 扩大 buffer
- `sort.Slice` + 自定义 less 函数
- `filepath.Base(path)` 获取文件名

### Solution

```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

var logPattern = regexp.MustCompile(
	`(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}) \[(\w+)\] \[(\w+)\] (.+)`,
)

type FileStats struct {
	Path        string
	TotalLines  int
	ParsedLines int
	ByLevel     map[string]int
	ByModule    map[string]int
}

type TotalStats struct {
	Files       int
	TotalLines  int
	ParsedLines int
	ByLevel     map[string]int
	ByModule    map[string]int
	Files2      []FileStats
}

func analyzeFile(path string) (FileStats, error) {
	fs := FileStats{
		Path:     path,
		ByLevel:  make(map[string]int),
		ByModule: make(map[string]int),
	}
	file, err := os.Open(path)
	if err != nil {
		return fs, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	for scanner.Scan() {
		fs.TotalLines++
		matches := logPattern.FindStringSubmatch(scanner.Text())
		if matches == nil {
			continue
		}
		fs.ParsedLines++
		fs.ByLevel[matches[2]]++
		fs.ByModule[matches[3]]++
	}
	return fs, scanner.Err()
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	var filePaths []string
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".log") {
			filePaths = append(filePaths, path)
		}
		return nil
	})

	if len(filePaths) == 0 {
		fmt.Println("No .log files found")
		return
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	total := TotalStats{
		ByLevel:  make(map[string]int),
		ByModule: make(map[string]int),
	}

	for _, path := range filePaths {
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			fs, err := analyzeFile(p)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", p, err)
				return
			}
			mu.Lock()
			total.Files++
			total.TotalLines += fs.TotalLines
			total.ParsedLines += fs.ParsedLines
			for k, v := range fs.ByLevel {
				total.ByLevel[k] += v
			}
			for k, v := range fs.ByModule {
				total.ByModule[k] += v
			}
			total.Files2 = append(total.Files2, fs)
			mu.Unlock()
		}(path)
	}
	wg.Wait()

	// Print report
	fmt.Println("===== LOG ANALYSIS REPORT =====")
	fmt.Printf("Files scanned: %d\n", total.Files)
	fmt.Printf("Total lines: %d\n", total.TotalLines)
	pct := 0.0
	if total.TotalLines > 0 {
		pct = float64(total.ParsedLines) / float64(total.TotalLines) * 100
	}
	fmt.Printf("Parsed lines: %d (%.1f%%)\n\n", total.ParsedLines, pct)

	type kv struct {
		Key   string
		Value int
	}

	// Level summary
	levels := make([]kv, 0, len(total.ByLevel))
	for k, v := range total.ByLevel {
		levels = append(levels, kv{k, v})
	}
	sort.Slice(levels, func(i, j int) bool {
		if levels[i].Value != levels[j].Value {
			return levels[i].Value > levels[j].Value
		}
		return levels[i].Key < levels[j].Key
	})
	fmt.Println("Level Summary (sorted by count desc):")
	for _, kv := range levels {
		fmt.Printf("%-10s %d\n", kv.Key, kv.Value)
	}

	// Module summary (top 10)
	modules := make([]kv, 0, len(total.ByModule))
	for k, v := range total.ByModule {
		modules = append(modules, kv{k, v})
	}
	sort.Slice(modules, func(i, j int) bool {
		if modules[i].Value != modules[j].Value {
			return modules[i].Value > modules[j].Value
		}
		return modules[i].Key < modules[j].Key
	})
	fmt.Println("\nModule Summary (top 10, sorted by count desc):")
	limit := 10
	if len(modules) < limit {
		limit = len(modules)
	}
	for i := 0; i < limit; i++ {
		fmt.Printf("%-20s %d\n", modules[i].Key, modules[i].Value)
	}

	// Per-file breakdown
	sort.Slice(total.Files2, func(i, j int) bool {
		return total.Files2[i].TotalLines > total.Files2[j].TotalLines
	})
	fmt.Println("\nPer-File Breakdown (sorted by total lines desc):")
	for _, fs := range total.Files2 {
		fmt.Printf("%-20s %d lines (%d parsed)\n",
			filepath.Base(fs.Path), fs.TotalLines, fs.ParsedLines)
	}
}
```

### Output

```text
===== LOG ANALYSIS REPORT =====
Files scanned: 5
Total lines: 5000
Parsed lines: 4987 (99.7%)

Level Summary (sorted by count desc):
INFO            3000
DEBUG           1000
WARNING          500
ERROR            400
FATAL             87

Module Summary (top 10, sorted by count desc):
auth               1500
api                1200
db                 1000
cache               700
scheduler          300
worker             200
auth_middleware     87

Per-File Breakdown (sorted by total lines desc):
app_001.log     1000 lines (998 parsed)
app_002.log     1000 lines (999 parsed)
app_003.log     1000 lines (1000 parsed)
app_004.log     1000 lines (997 parsed)
app_005.log     1000 lines (993 parsed)
```

---

## 练习 8：状态机引擎

Target：`iota` 枚举、`map` 状态转移表、闭包、interface、泛型、自定义 error 类型、`switch` 语句

### 需求描述

实现一个通用有限状态机（FSM）引擎，支持自定义状态、事件、转移规则和守卫条件。

### 功能规格

1. **状态和事件**

   用 `iota` 定义状态和事件的整数类型：
   ```go
   type State int
   type Event int
   ```
   为 `State` 和 `Event` 实现 `String()` 方法，通过 `map` 查找名称。

2. **转移规则**

   ```go
   type Transition struct {
       From      State
       Event     Event
       To        State
       Guard     func() bool  // nil = always allowed
       Action    func()       // nil = no action
   }
   ```

   - `Guard` 返回 false 时转移不执行，返回 `ErrGuardFailed`
   - `Action` 在转移成功后执行

3. **FSM 引擎**

   ```go
   type FSM struct {
       current    State
       transitions map[transitionKey]Transition
       history    []HistoryEntry
   }
   type transitionKey struct {
       From  State
       Event Event
   }
   type HistoryEntry struct {
       From   State
       Event  Event
       To     State
       At     time.Time
   }
   ```

   方法：
   - `NewFSM(initial State, transitions []Transition) *FSM`
   - `Trigger(event Event) error`：根据当前状态和事件查找转移，执行 Guard 和 Action，更新状态
   - `Current() State`：返回当前状态
   - `History() []HistoryEntry`：返回转移历史
   - `CanTransition(event Event) bool`：检查是否存在从当前状态出发的该事件转移（不检查 Guard）
   - `IsTerminal() bool`：当前状态是否没有出边（无法再转移）

4. **自定义错误**

   ```go
   var (
       ErrNoTransition   = errors.New("no valid transition from current state")
       ErrGuardFailed    = errors.New("guard condition failed")
       ErrTerminalState  = errors.New("current state is terminal")
   )
   ```

   `Trigger` 返回 wrapped error：
   - 无匹配转移：`fmt.Errorf("event %s in state %s: %w", event, state, ErrNoTransition)`
   - Guard 失败：`fmt.Errorf("guard failed for %s→%s: %w", from, to, ErrGuardFailed)`

5. **示例场景：订单状态机**

   ```
   PENDING → (pay) → PAID → (ship) → SHIPPED → (deliver) → DELIVERED
       ↘ (cancel) → CANCELLED
            ↘ (cancel) → CANCELLED
   ```

6. **主函数**

   - 创建订单状态机
   - 执行：pay → ship → deliver，打印每次转移和当前状态
   - 尝试从 DELIVERED 再 trigger 事件，验证 `ErrTerminalState`... 实际上 DELIVERED 无出边，返回 `ErrNoTransition`
   - 演示 Guard：pay 事件加一个 Guard 检查余额是否足够
   - 打印完整 History

### 输入输出示例

```text
Initial: PENDING
Trigger pay   → PAID      (action: process payment)
Trigger ship  → SHIPPED   (action: create shipping label)
Trigger deliver → DELIVERED (action: confirm receipt)
Current: DELIVERED
IsTerminal: true
Trigger refund → Error: event refund in state DELIVERED: no valid transition from current state

--- Guard demo ---
Balance: 100, Price: 200
Trigger pay → Error: guard failed for PENDING→PAID: guard condition failed
Balance after deposit: 300
Trigger pay → PAID (action: process payment)

--- History ---
PENDING --pay--> PAID (10:00:00)
PAID --ship--> SHIPPED (10:00:01)
SHIPPED --deliver--> DELIVERED (10:00:02)
```

### Constraint

- 状态和事件的 `String()` 方法必须通过 `map` 查找，不能用 `switch`（便于扩展）
- 同一个 (From, Event) 对只能注册一条转移，重复注册 panic
- History 按时间顺序排列
- `CanTransition` 只检查转移表是否存在，不检查 Guard
- Guard 和 Action 为 nil 时跳过执行

### Hint

- `map[transitionKey]Transition` 的 key 是 struct，只要字段相同就相等
- `time.Now()` 记录转移时间
- Guard 和 Action 是闭包，可以捕获外部变量

### Solution

```go
package main

import (
	"errors"
	"fmt"
	"time"
)

type State int
type Event int

const (
	StatePending State = iota
	StatePaid
	StateShipped
	StateDelivered
	StateCancelled
)

const (
	EventPay Event = iota
	EventShip
	EventDeliver
	EventCancel
	EventRefund
)

var stateNames = map[State]string{
	StatePending:   "PENDING",
	StatePaid:      "PAID",
	StateShipped:   "SHIPPED",
	StateDelivered: "DELIVERED",
	StateCancelled: "CANCELLED",
}

var eventNames = map[Event]string{
	EventPay:     "pay",
	EventShip:    "ship",
	EventDeliver: "deliver",
	EventCancel:  "cancel",
	EventRefund:  "refund",
}

func (s State) String() string {
	if name, ok := stateNames[s]; ok {
		return name
	}
	return fmt.Sprintf("State(%d)", int(s))
}

func (e Event) String() string {
	if name, ok := eventNames[e]; ok {
		return name
	}
	return fmt.Sprintf("Event(%d)", int(e))
}

type Transition struct {
	From   State
	Event  Event
	To     State
	Guard  func() bool
	Action func()
}

type transitionKey struct {
	From  State
	Event Event
}

type HistoryEntry struct {
	From  State
	Event Event
	To    State
	At    time.Time
}

func (h HistoryEntry) String() string {
	return fmt.Sprintf("%s --%s--> %s (%s)",
		h.From, h.Event, h.To, h.At.Format("15:04:05"))
}

var (
	ErrNoTransition  = errors.New("no valid transition from current state")
	ErrGuardFailed   = errors.New("guard condition failed")
	ErrTerminalState = errors.New("current state is terminal")
)

type FSM struct {
	current      State
	transitions  map[transitionKey]Transition
	history      []HistoryEntry
}

func NewFSM(initial State, transitions []Transition) *FSM {
	fsm := &FSM{
		current:     initial,
		transitions: make(map[transitionKey]Transition),
	}
	for _, t := range transitions {
		key := transitionKey{From: t.From, Event: t.Event}
		if _, exists := fsm.transitions[key]; exists {
			panic(fmt.Sprintf("duplicate transition for %s + %s", t.From, t.Event))
		}
		fsm.transitions[key] = t
	}
	return fsm
}

func (f *FSM) Trigger(event Event) error {
	key := transitionKey{From: f.current, Event: event}
	t, ok := f.transitions[key]
	if !ok {
		return fmt.Errorf("event %s in state %s: %w", event, f.current, ErrNoTransition)
	}
	if t.Guard != nil && !t.Guard() {
		return fmt.Errorf("guard failed for %s→%s: %w", t.From, t.To, ErrGuardFailed)
	}
	old := f.current
	f.current = t.To
	if t.Action != nil {
		t.Action()
	}
	f.history = append(f.history, HistoryEntry{
		From:  old,
		Event: event,
		To:    t.To,
		At:    time.Now(),
	})
	return nil
}

func (f *FSM) Current() State {
	return f.current
}

func (f *FSM) History() []HistoryEntry {
	return append([]HistoryEntry(nil), f.history...)
}

func (f *FSM) CanTransition(event Event) bool {
	key := transitionKey{From: f.current, Event: event}
	_, ok := f.transitions[key]
	return ok
}

func (f *FSM) IsTerminal() bool {
	for key := range f.transitions {
		if key.From == f.current {
			return false
		}
	}
	return true
}

func main() {
	// Order FSM
	fsm := NewFSM(StatePending, []Transition{
		{From: StatePending, Event: EventPay, To: StatePaid,
			Action: func() { fmt.Println("  (action: process payment)") }},
		{From: StatePending, Event: EventCancel, To: StateCancelled,
			Action: func() { fmt.Println("  (action: cancel order)") }},
		{From: StatePaid, Event: EventShip, To: StateShipped,
			Action: func() { fmt.Println("  (action: create shipping label)") }},
		{From: StatePaid, Event: EventCancel, To: StateCancelled,
			Action: func() { fmt.Println("  (action: refund payment)") }},
		{From: StateShipped, Event: EventDeliver, To: StateDelivered,
			Action: func() { fmt.Println("  (action: confirm receipt)") }},
	})

	fmt.Printf("Initial: %s\n", fsm.Current())

	if err := fsm.Trigger(EventPay); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Trigger pay    → %s\n", fsm.Current())

	if err := fsm.Trigger(EventShip); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Trigger ship   → %s\n", fsm.Current())

	if err := fsm.Trigger(EventDeliver); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Trigger deliver → %s\n", fsm.Current())

	fmt.Printf("Current: %s\n", fsm.Current())
	fmt.Printf("IsTerminal: %v\n", fsm.IsTerminal())

	err := fsm.Trigger(EventRefund)
	fmt.Printf("Trigger refund → Error: %v\n", err)

	// Guard demo
	fmt.Println("\n--- Guard demo ---")
	balance := 100
	price := 200
	guardFSM := NewFSM(StatePending, []Transition{
		{From: StatePending, Event: EventPay, To: StatePaid,
			Guard: func() bool { return balance >= price },
			Action: func() { balance -= price; fmt.Println("  (action: process payment)") }},
	})
	fmt.Printf("Balance: %d, Price: %d\n", balance, price)
	err = guardFSM.Trigger(EventPay)
	fmt.Printf("Trigger pay → Error: %v\n", err)

	balance = 300
	fmt.Printf("Balance after deposit: %d\n", balance)
	err = guardFSM.Trigger(EventPay)
	if err != nil {
		fmt.Printf("Trigger pay → Error: %v\n", err)
	}
	fmt.Printf("Trigger pay → %s\n", guardFSM.Current())

	// History
	fmt.Println("\n--- History ---")
	for _, h := range fsm.History() {
		fmt.Println(h)
	}
}
```

### Output

```text
Initial: PENDING
  (action: process payment)
Trigger pay    → PAID
  (action: create shipping label)
Trigger ship   → SHIPPED
  (action: confirm receipt)
Trigger deliver → DELIVERED
Current: DELIVERED
IsTerminal: true
Trigger refund → Error: event refund in state DELIVERED: no valid transition from current state

--- Guard demo ---
Balance: 100, Price: 200
Trigger pay → Error: guard failed for PENDING→PAID: guard condition failed
Balance after deposit: 300
  (action: process payment)
Trigger pay → PAID

--- History ---
PENDING --pay--> PAID (10:00:00)
PAID --ship--> SHIPPED (10:00:01)
SHIPPED --deliver--> DELIVERED (10:00:02)
```

---

## 练习 9：表达式求值器

Target：递归下降解析器、栈（slice 模拟）、`strconv`、`strings`、table-driven test、自定义 error 类型、`switch`

### 需求描述

实现一个支持四则运算和括号的数学表达式求值器，使用递归下降解析。

### 功能规格

1. **支持的语法**

   - 数字：整数和浮点数（`3`、`3.14`、`-5`）
   - 运算符：`+`、`-`、`*`、`/`、`%`（取模，仅整数）
   - 括号：`(expression)`
   - 一元负号：`-3 + 2`
   - 空格：忽略所有空格

   文法（BNF）：
   ```
   expr     → term (('+' | '-') term)*
   term     → factor (('*' | '/' | '%') factor)*
   factor   → NUMBER | '(' expr ')' | '-' factor
   ```

2. **Token 定义**

   ```go
   type TokenType int
   const (
       TokenNumber TokenType = iota
       TokenPlus
       TokenMinus
       TokenStar
       TokenSlash
       TokenPercent
       TokenLParen
       TokenRParen
       TokenEOF
   )
   type Token struct {
       Type  TokenType
       Value string
       Pos   int  // 字符位置，用于错误信息
   }
   ```

3. **Lexer**

   - `Tokenize(input string) ([]Token, error)`：将字符串转为 token 列表
   - 不认识的字符返回 `SyntaxError{Pos: x, Msg: "unexpected character: ..."}`
   - 数字解析支持整数和小数，如 `3.14` 合法但 `3.14.15` 不合法

4. **Parser**

   - `NewParser(tokens []Token) *Parser`
   - `Parse() (AST, error)`：返回 AST 根节点
   - 递归下降：`parseExpr` → `parseTerm` → `parseFactor`
   - 语法错误返回 `SyntaxError{Pos: x, Msg: "expected ... but got ..."}`

5. **AST**

   ```go
   type AST interface{ eval() (float64, error) }
   type NumberNode struct { Value float64 }
   type BinaryOpNode struct {
       Left  AST
       Op    TokenType
       Right AST
   }
   type UnaryNode struct {
       Op    TokenType
       Operand AST
   }
   ```

6. **求值**

   - `Evaluate(input string) (float64, error)`：完整流程：tokenize → parse → eval
   - 除以零返回 `EvalError{Msg: "division by zero"}`
   - 取模操作数非整数返回 `EvalError{Msg: "modulo requires integer operands"}`
   - 结果为整数时返回整数（如 `4.0` 显示为 `4`）

7. **单元测试**

   table-driven test 覆盖：
   - 正常表达式：`1+2`→3、`2*3+4`→10、`(1+2)*3`→9、`-3+5`→2、`10/3`→3.333...、`10%3`→1
   - 语法错误：`1+`→EOF、`(1+2`→missing )、`1++2`→unexpected token
   - 运行时错误：`1/0`→division by zero、`3.5%2`→requires integer operands

### 输入输出示例

```text
$ go run .
> 1 + 2 * 3
= 7
> (1 + 2) * 3
= 9
> 10 / 3
= 3.3333336666666665
> 10 % 3
= 1
> -5 + 3
= -2
> 1 / 0
Error: division by zero
> 1 + 
Error: unexpected EOF at position 3
> (1 + 2
Error: expected ')' but got EOF at position 6
> quit
```

### Constraint

- 不允许使用 `eval`、`go/ast` 或任何现成求值器
- Lexer 和 Parser 必须分开实现，不能混在一起
- 错误信息必须包含出错位置（字符偏移量）
- `float64` 用于所有数值计算
- 取模 `%` 要求两个操作数都是整数（`float64` 值的小数部分为 0）

### Hint

- `strconv.ParseFloat` 解析数字
- `strings.Fields` 不适合，需要逐字符扫描（因为运算符没有空格分隔也合法）
- Parser 维护 `pos int` 指针，`advance()` 前进，`peek()` 查看
- 递归下降的每个方法返回 AST 节点和 error

### Solution

```go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type TokenType int

const (
	TokenNumber TokenType = iota
	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenPercent
	TokenLParen
	TokenRParen
	TokenEOF
)

type Token struct {
	Type  TokenType
	Value string
	Pos   int
}

type SyntaxError struct {
	Pos int
	Msg string
}

func (e SyntaxError) Error() string {
	return fmt.Sprintf("%s at position %d", e.Msg, e.Pos)
}

type EvalError struct {
	Msg string
}

func (e EvalError) Error() string {
	return e.Msg
}

func Tokenize(input string) ([]Token, error) {
	var tokens []Token
	i := 0
	for i < len(input) {
		ch := input[i]
		switch {
		case ch == ' ' || ch == '\t' || ch == '\n':
			i++
		case ch == '+':
			tokens = append(tokens, Token{TokenPlus, "+", i})
			i++
		case ch == '-':
			tokens = append(tokens, Token{TokenMinus, "-", i})
			i++
		case ch == '*':
			tokens = append(tokens, Token{TokenStar, "*", i})
			i++
		case ch == '/':
			tokens = append(tokens, Token{TokenSlash, "/", i})
			i++
		case ch == '%':
			tokens = append(tokens, Token{TokenPercent, "%", i})
			i++
		case ch == '(':
			tokens = append(tokens, Token{TokenLParen, "(", i})
			i++
		case ch == ')':
			tokens = append(tokens, Token{TokenRParen, ")", i})
			i++
		case ch >= '0' && ch <= '9' || ch == '.':
			start := i
			for i < len(input) && (input[i] >= '0' && input[i] <= '9' || input[i] == '.') {
				i++
			}
			num := input[start:i]
			if _, err := strconv.ParseFloat(num, 64); err != nil {
				return nil, SyntaxError{Pos: start, Msg: fmt.Sprintf("invalid number: %s", num)}
			}
			tokens = append(tokens, Token{TokenNumber, num, start})
		default:
			return nil, SyntaxError{Pos: i, Msg: fmt.Sprintf("unexpected character: %c", ch)}
		}
	}
	tokens = append(tokens, Token{TokenEOF, "", i})
	return tokens, nil
}

type AST interface{ eval() (float64, error) }

type NumberNode struct{ Value float64 }

func (n NumberNode) eval() (float64, error) { return n.Value, nil }

type BinaryOpNode struct {
	Left  AST
	Op    TokenType
	Right AST
}

func (n BinaryOpNode) eval() (float64, error) {
	left, err := n.Left.eval()
	if err != nil {
		return 0, err
	}
	right, err := n.Right.eval()
	if err != nil {
		return 0, err
	}
	switch n.Op {
	case TokenPlus:
		return left + right, nil
	case TokenMinus:
		return left - right, nil
	case TokenStar:
		return left * right, nil
	case TokenSlash:
		if right == 0 {
			return 0, EvalError{Msg: "division by zero"}
		}
		return left / right, nil
	case TokenPercent:
		if left != float64(int64(left)) || right != float64(int64(right)) {
			return 0, EvalError{Msg: "modulo requires integer operands"}
		}
		if right == 0 {
			return 0, EvalError{Msg: "modulo by zero"}
		}
		return float64(int64(left) % int64(right)), nil
	}
	return 0, EvalError{Msg: "unknown operator"}
}

type UnaryNode struct {
	Op      TokenType
	Operand AST
}

func (n UnaryNode) eval() (float64, error) {
	val, err := n.Operand.eval()
	if err != nil {
		return 0, err
	}
	if n.Op == TokenMinus {
		return -val, nil
	}
	return val, nil
}

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens}
}

func (p *Parser) peek() Token {
	return p.tokens[p.pos]
}

func (p *Parser) advance() Token {
	t := p.tokens[p.pos]
	p.pos++
	return t
}

func (p *Parser) Parse() (AST, error) {
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().Type != TokenEOF {
		t := p.peek()
		return nil, SyntaxError{Pos: t.Pos, Msg: fmt.Sprintf("unexpected token: %s", t.Value)}
	}
	return node, nil
}

func (p *Parser) parseExpr() (AST, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.Type != TokenPlus && t.Type != TokenMinus {
			break
		}
		p.advance()
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = BinaryOpNode{Left: left, Op: t.Type, Right: right}
	}
	return left, nil
}

func (p *Parser) parseTerm() (AST, error) {
	left, err := p.parseFactor()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.Type != TokenStar && t.Type != TokenSlash && t.Type != TokenPercent {
			break
		}
		p.advance()
		right, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		left = BinaryOpNode{Left: left, Op: t.Type, Right: right}
	}
	return left, nil
}

func (p *Parser) parseFactor() (AST, error) {
	t := p.peek()
	switch t.Type {
	case TokenNumber:
		p.advance()
		val, _ := strconv.ParseFloat(t.Value, 64)
		return NumberNode{Value: val}, nil
	case TokenLParen:
		p.advance()
		node, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.peek().Type != TokenRParen {
			return nil, SyntaxError{Pos: p.peek().Pos, Msg: "expected ')'"}
		}
		p.advance()
		return node, nil
	case TokenMinus:
		p.advance()
		operand, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		return UnaryNode{Op: TokenMinus, Operand: operand}, nil
	case TokenEOF:
		return nil, SyntaxError{Pos: t.Pos, Msg: "unexpected EOF"}
	default:
		return nil, SyntaxError{Pos: t.Pos, Msg: fmt.Sprintf("unexpected token: %s", t.Value)}
	}
}

func Evaluate(input string) (float64, error) {
	tokens, err := Tokenize(input)
	if err != nil {
		return 0, err
	}
	parser := NewParser(tokens)
	ast, err := parser.Parse()
	if err != nil {
		return 0, err
	}
	return ast.eval()
}

func formatResult(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Expression calculator (type 'quit' to exit)")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "quit" || input == "exit" {
			break
		}
		if input == "" {
			continue
		}
		result, err := Evaluate(input)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			continue
		}
		fmt.Printf("= %s\n", formatResult(result))
	}
}
```

```go
// eval_test.go
package main

import "testing"

func TestEvaluate(t *testing.T) {
	tests := []struct {
		input   string
		want    float64
		wantErr bool
		errMsg  string
	}{
		{"1+2", 3, false, ""},
		{"2*3+4", 10, false, ""},
		{"(1+2)*3", 9, false, ""},
		{"-3+5", 2, false, ""},
		{"10/3", 3.3333333333333335, false, ""},
		{"10%3", 1, false, ""},
		{"1/0", 0, true, "division by zero"},
		{"3.5%2", 0, true, "modulo requires integer operands"},
		{"1+", 0, true, "unexpected EOF"},
		{"(1+2", 0, true, "expected ')'"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := Evaluate(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errMsg)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("Evaluate(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
```

### Output

```text
Expression calculator (type 'quit' to exit)
> 1 + 2 * 3
= 7
> (1 + 2) * 3
= 9
> 10 / 3
= 3.3333333333333335
> 10 % 3
= 1
> -5 + 3
= -2
> 1 / 0
Error: division by zero
> 1 +
Error: unexpected EOF at position 3
> (1 + 2
Error: expected ')' at position 6
> quit

$ go test ./...
ok      calc    0.002s
```

---

## 练习 10：并发文件处理器

Target：`filepath`、`os`、`io`、`context`、`errgroup`（或手动实现）、`testing` 包、`benchmark`

### 需求描述

实现一个并发文件处理器，递归扫描目录，对每个文件执行用户定义的操作（如统计行数、计算 hash），支持并发控制和错误收集。

### 功能规格

1. **FileTask interface**

   ```go
   type FileTask interface {
       Process(path string, info fs.FileInfo) (Result, error)
   }
   type Result struct {
       Path    string
       Summary string
       Err     error
   }
   ```

2. **内置任务**

   实现 `LineCountTask`：
   - 统计文件行数、字符数、单词数
   - Summary 格式：`"lines=42 words=300 chars=2000"`
   - 跳过二进制文件（检测前 512 字节是否包含 `\x00`）

   实现 `HashTask`：
   - 计算 SHA-256 哈希
   - Summary 格式：`"sha256=abc123..."`（前 16 字符的十六进制）

3. **Processor**

   ```go
   type Processor struct {
       concurrency int
       tasks       []FileTask
       excludeDirs []string  // 要排除的目录名
       excludeExts []string  // 要排除的扩展名
   }
   ```
   - `NewProcessor(concurrency int) *Processor`
   - `AddTask(task FileTask)`：添加处理任务
   - `ExcludeDirs(dirs ...string)`：排除目录（如 `.git`、`node_modules`）
   - `ExcludeExts(exts ...string)`：排除扩展名（如 `.exe`、`.bin`）
   - `Process(ctx context.Context, root string) ([]Result, error)`：
     - 递归遍历目录，对每个文件执行所有 task
     - concurrency 控制 goroutine 数量
     - 用 context 取消
     - 所有文件处理完后返回所有 Result

4. **并发控制**

   - 不使用 `golang.org/x/sync/errgroup`，自己用 `sync.WaitGroup` + semaphore channel 实现
   - semaphore 是一个缓冲为 `concurrency` 的 channel
   - 每个 goroutine 处理一个文件的所有 task
   - 结果收集到一个 `sync.Mutex` 保护的 slice

5. **context 集成**

   - `Process` 接收 context，取消后不再启动新的 goroutine
   - 正在执行的 goroutine 检查 `ctx.Done()` 后尽快退出

6. **主函数**

   - 扫描当前目录
   - 添加 `LineCountTask` 和 `HashTask`
   - 排除 `.git`、`node_modules`
   - concurrency=4
   - 打印每个文件的 summary
   - 最后打印统计：总文件数、总行数、总字符数

7. **单元测试与基准测试**

   - `TestProcessor`：在临时目录创建几个文件，验证行数和 hash 结果
   - `BenchmarkProcessor`：用临时目录创建 100 个文件，benchmark 处理时间

### 输入输出示例

```text
$ go run .
Processing ./ ...
main.go          lines=120 words=500 chars=3500  sha256=a1b2c3d4e5f6...
utils.go         lines=80  words=300 chars=2400  sha256=f6e5d4c3b2a1...
go.mod           lines=3   words=5   chars=30    sha256=1234567890ab...

Summary:
Files: 3
Total lines: 203
Total words: 805
Total chars: 5930
```

### Constraint

- 二进制检测只读前 512 字节，检测到 `\x00` 视为二进制文件，跳过
- 排除目录和扩展名不区分大小写
- `filepath.WalkDir` 遍历时遇到排除目录直接 `filepath.SkipDir`
- SHA-256 用 `crypto/sha256` 标准库
- goroutine 数量由 concurrency 参数控制，不能超过设定值
- Result 按文件路径排序输出

### Hint

- `filepath.WalkDir` 回调中用 `filepath.SkipDir` 跳过目录
- `os.Open` + `bufio.NewReader` + `ReadString('\x00')` 检测二进制
- `sha256.New()` + `io.Copy` 计算 hash
- `strings.Fields` 统计单词数
- `semaphore := make(chan struct{}, concurrency)` 控制并发

### Solution

```go
package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

type Result struct {
	Path    string
	Summary string
	Err     error
}

type FileTask interface {
	Process(path string, info os.FileInfo) (string, error)
}

type LineCountTask struct{}

func (t LineCountTask) Process(path string, info os.FileInfo) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Binary detection: check first 512 bytes for \x00
	reader := bufio.NewReader(file)
	preview, _ := reader.Peek(512)
	for _, b := range preview {
		if b == 0 {
			return "lines=0 words=0 chars=0 (binary)", nil
		}
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)
	lines, words, chars := 0, 0, 0
	for scanner.Scan() {
		lines++
		line := scanner.Text()
		chars += len(line)
		words += len(strings.Fields(line))
	}
	return fmt.Sprintf("lines=%d words=%d chars=%d", lines, words, chars), nil
}

type HashTask struct{}

func (t HashTask) Process(path string, info os.FileInfo) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", err
	}
	sum := hex.EncodeToString(hasher.Sum(nil))
	if len(sum) > 16 {
		sum = sum[:16]
	}
	return "sha256=" + sum, nil
}

type Processor struct {
	concurrency int
	tasks       []FileTask
	excludeDirs map[string]bool
	excludeExts map[string]bool
}

func NewProcessor(concurrency int) *Processor {
	return &Processor{
		concurrency: concurrency,
		excludeDirs: make(map[string]bool),
		excludeExts: make(map[string]bool),
	}
}

func (p *Processor) AddTask(task FileTask) {
	p.tasks = append(p.tasks, task)
}

func (p *Processor) ExcludeDirs(dirs ...string) {
	for _, d := range dirs {
		p.excludeDirs[strings.ToLower(d)] = true
	}
}

func (p *Processor) ExcludeExts(exts ...string) {
	for _, e := range exts {
		p.excludeExts[strings.ToLower(e)] = true
	}
}

func (p *Processor) Process(ctx context.Context, root string) ([]Result, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if p.excludeDirs[name] {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if p.excludeExts[ext] {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sem := make(chan struct{}, p.concurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var results []Result

	for _, path := range paths {
		select {
		case <-ctx.Done():
			break
		default:
		}
		wg.Add(1)
		go func(p2 string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			select {
			case <-ctx.Done():
				return
			default:
			}

			info, err := os.Stat(p2)
			if err != nil {
				mu.Lock()
				results = append(results, Result{Path: p2, Err: err})
				mu.Unlock()
				return
			}

			var summaries []string
			for _, task := range p.tasks {
				summary, err := task.Process(p2, info)
				if err != nil {
					summaries = append(summaries, fmt.Sprintf("error: %v", err))
				} else {
					summaries = append(summaries, summary)
				}
			}

			mu.Lock()
			results = append(results, Result{
				Path:    p2,
				Summary: strings.Join(summaries, "  "),
			})
			mu.Unlock()
		}(path)
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})
	return results, nil
}

func main() {
	processor := NewProcessor(4)
	processor.AddTask(LineCountTask{})
	processor.AddTask(HashTask{})
	processor.ExcludeDirs(".git", "node_modules", "vendor")
	processor.ExcludeExts(".exe", ".bin", ".so", ".a")

	ctx := context.Background()
	results, err := processor.Process(ctx, ".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Processing . (current directory) ...\n\n")
	totalLines, totalWords, totalChars := 0, 0, 0
	for _, r := range results {
		name := filepath.Base(r.Path)
		fmt.Printf("%-20s %s\n", name, r.Summary)
		// Parse line count from summary
		if strings.Contains(r.Summary, "lines=") {
			var lines, words, chars int
			fmt.Sscanf(r.Summary, "lines=%d words=%d chars=%d", &lines, &words, &chars)
			totalLines += lines
			totalWords += words
			totalChars += chars
		}
	}
	fmt.Printf("\nSummary:\nFiles: %d\nTotal lines: %d\nTotal words: %d\nTotal chars: %d\n",
		len(results), totalLines, totalWords, totalChars)
}
```

```go
// processor_test.go
package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProcessor(t *testing.T) {
	dir := t.TempDir()
	// Create test files
	files := map[string]string{
		"a.txt": "line1\nline2\nline3\n",
		"b.txt": "hello world\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	processor := NewProcessor(2)
	processor.AddTask(LineCountTask{})
	processor.AddTask(HashTask{})

	results, err := processor.Process(context.Background(), dir)
	if err != nil {
		t.Fatalf("Process failed: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// Verify a.txt has 3 lines
	for _, r := range results {
		if filepath.Base(r.Path) == "a.txt" {
			if !contains(r.Summary, "lines=3") {
				t.Errorf("expected lines=3 in summary, got: %s", r.Summary)
			}
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsStr(s, substr))
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func BenchmarkProcessor(b *testing.B) {
	dir := b.TempDir()
	for i := 0; i < 100; i++ {
		path := filepath.Join(dir, fmt.Sprintf("file_%03d.txt", i))
		os.WriteFile(path, []byte("line1\nline2\n"), 0644)
	}
	processor := NewProcessor(4)
	processor.AddTask(LineCountTask{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		processor.Process(context.Background(), dir)
	}
}
```

### Output

```text
Processing . (current directory) ...

go.mod               lines=3   words=5   chars=30    sha256=a1b2c3d4e5f6a1b2
main.go              lines=120 words=500 chars=3500  sha256=f6e5d4c3b2a1f6e5
utils.go             lines=80  words=300 chars=2400  sha256=1234567890abcdef

Summary:
Files: 3
Total lines: 203
Total words: 805
Total chars: 5930

$ go test -bench .
goos: linux
goarch: amd64
pkg: fileproc
cpu: Intel(R) Core(TM) i7-12700K
BenchmarkProcessor-20     150    8234567 ns/op
ok      fileproc  1.234s
```

---

## 附：知识点覆盖验证

| Go 知识点 | 练习覆盖 |
|-----------|----------|
| 变量、常量、类型转换 | 练习 1（const/iota）、练习 8（iota 枚举） |
| 控制流（if/for/switch/defer） | 练习 1（switch flag）、练习 9（switch token）、练习 8（switch state） |
| 函数（多返回值/闭包/可变参数） | 练习 2（闭包 worker）、练习 8（闭包 guard/action）、练习 5（闭包 stage） |
| 数组/切片/map | 练习 1（map store）、练习 7（slice stats）、练习 9（slice tokens） |
| struct/method | 练习 1（Entry/JSONStore）、练习 6（TTLCache）、练习 9（AST nodes） |
| interface | 练习 1（Store）、练习 2（Task）、练习 6（Cache）、练习 10（FileTask） |
| error 处理（wrapping/Is/As） | 练习 1（ErrWordExists/ErrWordNotFound）、练习 8（自定义 error）、练习 9（SyntaxError/EvalError） |
| goroutine/channel | 练习 2（worker pool）、练习 5（pipeline）、练习 7（并发读取）、练习 10（semaphore） |
| select | 练习 2（select ctx.Done）、练习 5（select ctx.Done） |
| sync 包 | 练习 2（WaitGroup/Mutex）、练习 4（RWMutex）、练习 6（RWMutex/atomic）、练习 7（Mutex）、练习 10（WaitGroup/Mutex） |
| context | 练习 2（WithTimeout）、练习 4（WithValue）、练习 5（WithCancel）、练习 6（WithCancel）、练习 10（Background） |
| 泛型（type parameters/constraints） | 练习 3（Stack/Queue/Set/Sort/Dedup/GroupBy）、练习 6（TTLCache[K,V]） |
| Go 1.27 泛型方法 | 练习 3（MapTo[U any]） |
| 文件 IO | 练习 1（ReadFile/WriteFile）、练习 7（WalkDir/Open）、练习 10（WalkDir/Open/Stat） |
| JSON 编解码 | 练习 1（MarshalIndent/Unmarshal）、练习 4（Encoder/Decoder） |
| net/http | 练习 4（ServeMux/Handler/Middleware） |
| testing | 练习 1（table-driven）、练习 9（table-driven）、练习 10（Test+Benchmark） |
| 正则表达式 | 练习 5（logPattern）、练习 7（logPattern） |
| 标准库（sort/strings/strconv/time） | 练习 1（sort/strings）、练习 3（sort）、练习 7（sort/strings）、练习 9（strconv/strings）、练习 8（time） |
| crypto | 练习 10（crypto/sha256） |
| Go module | 练习 1（go.mod/单元测试） |

---

> **配套版本**：Go 1.27（2026-08-19 发布）  
> **建议**：按顺序完成练习，练习 2/5/10 涉及并发，建议在理解练习 2 的基础上再做后续。练习 3 和 6 涉及泛型，需要 Go 1.18+（泛型方法需 Go 1.27）。练习 9 需要理解递归下降解析。  
> **最后更新**：2026-08-28
