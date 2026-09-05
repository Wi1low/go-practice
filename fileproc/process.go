package fileproc

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Wi1low/go-practice/fileproc/errgroup"
)

type Processor struct {
	concurrency int
	tasks       []FileTask
	eg          *errgroup.Group
	excludeDirs []string
	excludeExts []string
	results     []Result
	mu          sync.Mutex
}

func NewProcessor(concurrency int) *Processor {
	p := &Processor{
		concurrency: concurrency,
		tasks:       make([]FileTask, 0, 8),
		excludeDirs: make([]string, 0, 8),
		excludeExts: make([]string, 0, 8),
		results:     make([]Result, 0, 32),
	}
	// p.eg.SetLimit(concurrency)
	return p
}

func (p *Processor) appendResult(result Result) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.results = append(p.results, result)
}

func (p *Processor) AddTask(task ...FileTask) {
	p.tasks = append(p.tasks, task...)
}
func (p *Processor) ExcludeDirs(dirs ...string) {
	p.excludeDirs = append(p.excludeDirs, dirs...)
}
func (p *Processor) ExcludeExts(exts ...string) {
	p.excludeExts = append(p.excludeExts, exts...)
}

// Process
//   - 递归遍历目录，对每个文件执行所有 task
//   - concurrency 控制 goroutine 数量
//   - 用 context 取消
//   - 所有文件处理完后返回所有 Result
func (p *Processor) Process(ctx context.Context, root string) ([]Result, error) {
	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(p.concurrency)
	p.eg = eg

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// check dir
		if d.IsDir() {
			// check excludeDirs
			for _, ed := range p.excludeDirs {
				if ed == d.Name() {
					return fs.SkipDir
				}
			}
			// 目录只负责遍历，不参与处理，否则 os.ReadFile(目录) 会报错
			return nil
		} else {
			// check exclude Extension
			for _, e := range p.excludeExts {
				// e -> .xxx
				// so e[1:] -> xxx
				if strings.HasSuffix(d.Name(), e) {
					return nil
				}
			}
		}
		// not exclude dir or ext
		// fan-out task
		p.eg.Go(func() error {
			// debug
			fmt.Println("process go func file name: ", path)
			// do process for every file
			for _, task := range p.tasks {
				select {
				case <-ctx.Done():
					return ctx.Err()
				default:
					info, err := d.Info()
					if err != nil {
						return err
					}
					result, err := task.Process(path, info)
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
	if err != nil {
		fmt.Println("walk func error:", err)
	}
	err = p.eg.Wait()
	return p.results, err
}

// func (p *Processor) process(ctx context.Context, root string) ([]Result, error) {
// 	return nil, nil
// }
