package chanproc

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// ProjectRoot 返回当前项目根目录的绝对路径（基于调用者的文件位置）
func ProjectRoot() string {
	// 获取当前调用者的文件名（即调用该函数的测试文件）
	_, filename, _, ok := runtime.Caller(1)
	if !ok {
		panic("failed to get caller info")
	}
	// 从测试文件所在目录开始，向上查找包含 go.mod 的目录
	dir := filepath.Dir(filename)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir { // 到达根目录仍未找到
			panic("go.mod not found")
		}
		dir = parent
	}
}

func TestProcess(t *testing.T) {
	//从 os.Stdin 或指定文件读取日志
	// minLevel 设为 WARNING
	// fan-out 3 个 filter goroutine
	// 输出统计结果到 os.Stdout
	file, err := os.OpenFile(filepath.Join(ProjectRoot(), "log", "app.log"), os.O_RDWR, 0644)
	if err != nil {
		t.Error(err)
		return
	}
	defer file.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	reader := Reader(ctx, file)

	parseLog := Parser(ctx, reader)

	fanin := Merge(ctx, Filter(ctx, parseLog, "INFO"), Filter(ctx, parseLog, "INFO"), Filter(ctx, parseLog, "INFO"))

	aggr := Aggregator(ctx, fanin)

	Sink(os.Stdout, aggr)
}
