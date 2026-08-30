package concurrent

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrPoolClosed = errors.New("worker pool is closed")

type WorkPool struct {
	size   int
	taskCh chan Task
	quit   chan struct{}
	wg     sync.WaitGroup
	// mu     sync.Mutex
	once sync.Once
}

func NewWorkerPool(size int) *WorkPool {
	// cc review
	if size <= 0 {
		panic("size must be greate than 0")
	}
	return &WorkPool{
		size:   size,
		taskCh: make(chan Task, size*2),
		quit:   make(chan struct{}),
	}
}

func (p *WorkPool) Submit(task Task) error {
	select {
	case <-p.quit:
		return ErrPoolClosed
	case p.taskCh <- task:
		return nil
	}
}

func (p *WorkPool) handle(ctx context.Context, resultsCh chan Result) {
	defer p.wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("context done", ctx.Err())
			return
		// case <-p.quit:
		// 	fmt.Println(ErrPoolClosed.Error())
		// 	return
		// new
		case task, ok := <-p.taskCh:
			if !ok {
				return
			}
			result, err := task.Excute()
			if err != nil {
				result.Err = err
			}
			select {
			case <-ctx.Done():
				return
			case resultsCh <- result:
			}
		}
	}
}

func (p *WorkPool) Start(ctx context.Context) <-chan Result {
	results := make(chan Result, p.size)

	for i := 0; i < p.size; i++ {
		p.wg.Add(1)
		go p.handle(ctx, results)
	}

	go func() {
		p.wg.Wait()
		close(results)
	}()
	return results
}
func (p *WorkPool) Shundown() {
	p.once.Do(func() {
		close(p.quit)
		close(p.taskCh)
	})
}
