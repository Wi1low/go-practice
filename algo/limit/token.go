package limit

import (
	"fmt"
	"sync"
	"time"
)

type token struct{}

type Token struct {
	// token represent the token bucket available number can be accessed
	token chan token
	// rate controls the bucket speed
	rate time.Duration
	// n tokens will be produce every rate
	n int
	// max tokens in bucket
	max    int
	quitCh chan token

	ticker *time.Ticker
	once   sync.Once
}

func NewToken(duration time.Duration, n, max int) *Token {
	if duration <= 0 || n <= 0 {
		panic("duration and n not can be nagative")
	}

	rate := duration / time.Duration(n)
	t := &Token{
		token:  make(chan token, max),
		rate:   rate,
		n:      n,
		ticker: time.NewTicker(rate),
		max:    max,
		quitCh: make(chan token),
	}
	t.fullToken()
	go t.tiktik()
	return t
}
func (t *Token) Allow() bool {
	select {
	case <-t.token:
		return true
	default:
		return false
	}
}
func (t *Token) Close() {
	t.once.Do(func() {
		t.ticker.Stop()
		close(t.quitCh)
	})
}
func (t *Token) Len() int {
	return len(t.token)
}
func (t *Token) fullToken() {
	for i := 0; i < t.max; i++ {
		t.token <- token{}
	}
}

// tiktik mocks a drop of water into bucket
func (t *Token) tiktik() {
	for {
		select {
		case <-t.ticker.C:
			select {
			case t.token <- token{}:
			default:
				fmt.Println("no capacity wait...")
			}
		case <-t.quitCh:
			return
		}
	}
}
