package errgroup

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestErrGroup(t *testing.T) {
	eg, ctx := WithContext(context.Background())

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			}
		}
	}()
	for i := 0; i < 10; i++ {
		i := i
		eg.Go(func() error {
			if i == 5 {
				return errors.New("test error")
			}
			return nil
		})
	}
	if err := eg.Wait(); err != nil {
		fmt.Println(err)
	}
}
