package fsm

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

type State int

const (
	StatePending State = iota
	StatePaid
	StateShipped
	StateDeliverd
	StateCanceled
	StateTerminal
)

var sMap = map[State]string{
	StatePending:  "PENDING",
	StatePaid:     "PAID",
	StateShipped:  "SHIPPED",
	StateDeliverd: "DELIVERD",
	StateCanceled: "CANCELED",
	StateTerminal: "TERMINAL",
}

func (s State) String() string {
	return sMap[s]
}

type Event int

const (
	EventPay Event = iota
	EventShip
	EventDeliver
	EventCancel
)

var eMap = map[Event]string{
	EventPay:     "Pay",
	EventShip:    "Ship",
	EventDeliver: "Deliver",
	EventCancel:  "cancel",
}

func (e Event) String() string {
	return eMap[e]
}

var (
	ErrGuardFailed   = errors.New("guard condition failed")
	ErrNoTransition  = errors.New("no valid transition from current state")
	ErrTerminalState = errors.New("current state is terminal")
)

// Transition rules
type Transition struct {
	From  State
	Event Event
	To    State

	// Guard does not excution when it returns false
	Guard func() bool // nil = always allowed

	// Action excutes after the transition success
	Action func() // nil = no action
}

type FSM struct {
	cur         State
	transitions map[transitionKey]Transition
	// front is oldest, otherwise is newly
	history []HistoryEntry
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

func (he HistoryEntry) String() string {
	return fmt.Sprintf("from %s to %s trigger by event %s at (%s)",
		sMap[he.From],
		sMap[he.To],
		eMap[he.Event],
		he.At,
	)
}

func NewFSM(initial State, transitions []Transition) *FSM {
	trans := make(map[transitionKey]Transition, len(transitions))

	for _, tran := range transitions {
		key := transitionKey{
			From:  tran.From,
			Event: tran.Event,
		}
		trans[key] = tran
	}

	return &FSM{
		transitions: trans,
		history:     make([]HistoryEntry, 0, 16),
	}
}

// Trigger according to current state and event search transition,
// excute Guard and Action func, finally, updating the state
func (f *FSM) Trigger(e Event) error {
	if f.IsTerminal() {
		return fmt.Errorf("fsm is standing end of state,err: %w", ErrTerminalState)
	}
	if !f.CanTransition(e) {
		return fmt.Errorf("event %s in state %s: %w", e, f.cur, ErrNoTransition)
	}
	tkey := transitionKey{
		From:  f.cur,
		Event: e,
	}
	var tran Transition
	for k, v := range f.transitions {
		if k == tkey {
			tran = v
		}
	}
	if tran.Guard != nil {
		if !tran.Guard() {
			return fmt.Errorf("guard failed for %s→%s: %w", f.cur, tran.To, ErrGuardFailed)
		}
	}

	// starting migration
	he := HistoryEntry{
		From:  f.cur,
		Event: tran.Event,
		To:    tran.To,
		At:    time.Now(),
	}
	f.history = append(f.history, he)
	f.cur = tran.To
	// end

	if tran.Action != nil {
		tran.Action()
	}

	return nil
}

// Current returns the current state
func (f *FSM) Current() State {
	return f.cur
}

// History returns the history entry of transition
func (f *FSM) History() []HistoryEntry {
	temp := slices.Clone(f.history)
	slices.Reverse(temp)
	return temp
}

// CanTransition check wherther exist path that come from currrent state to event transition or not
//
// (No checking Guard func)
func (f *FSM) CanTransition(e Event) bool {
	tranKey := transitionKey{
		From:  f.cur,
		Event: e,
	}
	for k := range f.transitions {
		if k == tranKey {
			return true
		}
	}
	return false
}

// IsTerminal check current state have edge or not,
// which means fsm can not transition
func (f *FSM) IsTerminal() bool {
	for k, v := range f.transitions {
		if k.From != f.cur {
			continue
		}
		if v.To.String() == "TERMINAL" {
			return true
		}
	}
	return false
}
