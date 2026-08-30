package concurrent

import "time"

type Task interface {
	Excute() (Result, error)
}

type SquareTask struct {
	id int
	n  int
}

func NewSquareTask(id int, n int) *SquareTask {
	return &SquareTask{id: id, n: n}
}

func (s *SquareTask) Excute() (Result, error) {
	start := time.Now()
	time.Sleep(time.Duration(s.n) * 10 * time.Millisecond)
	return Result{
		ID:       s.id,
		Output:   s.n * s.n,
		Duration: time.Since(start),
	}, nil
}
