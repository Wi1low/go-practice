package fsm

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFSM(t *testing.T) {
	amount := 30
	paytran := Transition{
		From:  StatePending,
		Event: EventPay,
		To:    StatePaid,
		Guard: func() bool {
			return amount > 20
		},
		Action: func() {
			fmt.Println("paytran has done")
		},
	}
	shiptran := Transition{
		From:  StatePaid,
		Event: EventShip,
		To:    StateShipped,
		Guard: nil,
		Action: func() {
			fmt.Println("shiptran has done")
		},
	}
	delitrans := Transition{
		From:  StateShipped,
		Event: EventDeliver,
		To:    StateDeliverd,
		Guard: nil,
		Action: func() {
			fmt.Println("delitran has done")
		},
	}
	trans := []Transition{paytran, shiptran, delitrans}
	fsm := NewFSM(StatePending, trans)
	assert.True(t, fsm.CanTransition(EventPay))
	assert.False(t, fsm.CanTransition(EventShip))

	printHistory(t, fsm.history)
	// pay
	assert.Nil(t, fsm.Trigger(EventPay))
	assert.Equal(t, fsm.cur, StatePaid)
	// ship
	assert.Nil(t, fsm.Trigger(EventShip))
	assert.Equal(t, fsm.cur, StateShipped)
	// deliver
	assert.Nil(t, fsm.Trigger(EventDeliver))
	assert.Equal(t, fsm.cur, StateDeliverd)

	// deliver again (but it was arrived at terminal under the case )
	assert.NotNil(t, fsm.Trigger(EventDeliver))

	printHistory(t, fsm.history)
}
func TestFSMGaurd(t *testing.T) {
	amount := 19
	paytran := Transition{
		From:  StatePending,
		Event: EventPay,
		To:    StatePaid,
		Guard: func() bool {
			return amount >= 20
		},
		Action: func() {
			fmt.Println("paytran has done")
		},
	}
	shiptran := Transition{
		From:  StatePaid,
		Event: EventShip,
		To:    StateShipped,
		Guard: nil,
		Action: func() {
			fmt.Println("shiptran has done")
		},
	}
	delitrans := Transition{
		From:  StateShipped,
		Event: EventDeliver,
		To:    StateDeliverd,
		Guard: nil,
		Action: func() {
			fmt.Println("delitran has done")
		},
	}
	trans := []Transition{paytran, shiptran, delitrans}
	fsm := NewFSM(StatePending, trans)

	printHistory(t, fsm.history)
	// pay
	assert.NotNil(t, fsm.Trigger(EventPay))
	assert.Equal(t, fsm.cur, StatePending)

	printHistory(t, fsm.history)
}
func printHistory(t *testing.T, historys []HistoryEntry) {
	for _, his := range historys {
		fmt.Printf("%v\n", his)
	}
	fmt.Println()
}
