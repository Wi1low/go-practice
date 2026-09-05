package errgroup

import (
	"context"
	"fmt"
	"sync"
)

type Group struct {
	wg       sync.WaitGroup
	sem      chan struct{}
	once     sync.Once
	cancelFn func(error)
	err      error
}

// WithContext 创建一个新的 Group 和一个派生的 Context。
// 当 Go 方法启动的函数首次返回非 nil 错误或 Wait 方法返回时，该 Context 会被取消。
func WithContext(ctx context.Context) (*Group, context.Context) {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Group{cancelFn: cancel}, ctx
}

// Go 启动一个新的 goroutine 来执行函数 f。
// 当第一个函数返回非 nil 错误时，会取消关联的 Context。
func (g *Group) Go(f func() error) {
	if g.sem != nil {
		g.sem <- struct{}{}
	}

	g.wg.Add(1)
	go func() {
		defer func() {
			if g.sem != nil {
				<-g.sem
			}
			g.wg.Done()
		}()

		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				if g.cancelFn != nil {
					g.cancelFn(err)
				}
			})
		}
	}()
}

// Wait 等待所有由 Go 方法启动的 goroutine 完成
// 然后返回第一个非 nil 的错误（如果有）
func (g *Group) Wait() error {
	g.wg.Wait()
	if g.cancelFn != nil {
		g.cancelFn(g.err)
	}
	return g.err
}

// TryGo 尝试启动一个新的 goroutine 来执行函数 f。
// 如果当前活跃的 goroutine 数量已达到限制，则不会启动新 goroutine 并返回 false
func (g *Group) TryGo(f func() error) bool {
	if g.sem != nil {
		select {
		case g.sem <- struct{}{}:
		default:
			return false
		}
	}

	g.wg.Add(1)
	go func() {
		defer func() {
			if g.sem != nil {
				<-g.sem
			}
			g.wg.Done()
		}()

		if err := f(); err != nil {
			g.once.Do(func() {
				g.err = err
				if g.cancelFn != nil {
					g.cancelFn(err)
				}
			})
		}
	}()
	return true
}

// SetLimit 限制 Group 中活跃 goroutine 的最大数量。
// 传入负数表示无限制。
func (g *Group) SetLimit(n int) {
	// no limit
	if n < 0 {
		g.sem = nil
		return
	}
	if active := len(g.sem); active != 0 {
		panic(fmt.Errorf("cur errgroup is active,so can not set limit"))
	}
	g.sem = make(chan struct{}, n)
	// g.concurrence = n
}
