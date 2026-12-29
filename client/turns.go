package client

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// turns lets the requests of a Client go one at a time and evenly spaced. A request that got a 429
// takes the turn and keeps it until Bitbucket answers it or an attempt gets no answer; only the first
// in line can go before it.
type turns struct {
	// line is held by the first request in line, so only that one can still go before a refused one.
	line lock
	// turn is held by the request that may go.
	turn lock
	// spacing is the time between two requests, 0 for no limit.
	spacing time.Duration
	// next is when the next request may go; only the holder of turn uses it.
	next time.Time
	// kept says a request that got a 429 has the turn.
	kept atomic.Bool
	// refusals counts the tries in a row that got another 429; any other answer starts it again.
	refusals atomic.Int32
	// waited is how long those tries waited together, once there are any; only the holder of turn uses it.
	waited time.Duration
}

// newTurns returns the turns of a Client that sends perSecond requests a second at most, or without a
// limit when that is 0.
func newTurns(perSecond int) *turns {
	t := &turns{line: newLock(), turn: newLock()}
	if perSecond > 0 {
		t.spacing = time.Second / time.Duration(perSecond)
	}

	return t
}

// wait returns when the next request may go, or fails when ctx ends first.
func (t *turns) wait(ctx context.Context) error {
	if err := t.line.take(ctx); err != nil {
		return t.ended(err)
	}
	defer t.line.release()

	if err := t.turn.take(ctx); err != nil {
		return t.ended(err)
	}
	defer t.turn.release()

	if err := sleep(ctx, time.Until(t.next)); err != nil {
		return t.ended(err)
	}
	t.spaceNext()

	return nil
}

// spaceNext makes the next request wait its spacing from now; the caller holds the turn.
func (t *turns) spaceNext() {
	t.next = time.Now().Add(t.spacing)
}

// refused counts a try that got another 429 after wait; the caller holds the turn.
func (t *turns) refused(wait time.Duration) {
	if t.refusals.Add(1) == 1 {
		t.waited = 0
	}

	t.waited += wait
}

// ended is the error of a request whose context ended with cause before its turn came.
func (t *turns) ended(cause error) error {
	if t.kept.Load() {
		return fmt.Errorf("waiting for its turn while Bitbucket answers 429: %w", cause)
	}

	return fmt.Errorf("waiting for its turn: %w", cause)
}

// lock is a mutex whose wait can end with a context.
type lock chan struct{}

func newLock() lock {
	return make(lock, 1)
}

// take holds the lock once it is free, or returns ctx's cause when ctx ends first.
func (l lock) take(ctx context.Context) error {
	select {
	case l <- struct{}{}:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

func (l lock) release() {
	<-l
}
