package concurrent

import "time"

type Result struct {
	// task id
	ID int
	// excution result
	Output any
	// excution time
	Duration time.Duration
	// excution err
	Err error
}
