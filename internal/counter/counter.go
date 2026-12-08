// Package counter is the counter, an actor that implements its contract,
// and the supervisor that runs it.
package counter

import (
	"context"
	"errors"

	"braid.services/actor"
	"braid.services/proc"

	counterv1 "github.com/braid-services/example/gen/counter/v1"
)

// Counter keeps a running total. Its goroutine handles one message at a
// time, so the total needs no lock.
type Counter struct {
	counterv1.UnimplementedCounterHandler
	total int64
}

// Init runs at each start of the counter, its supervisor's restarts
// included.
func (*Counter) Init(ctx context.Context) error {
	actor.Log(ctx).Info("counter: started")
	return nil
}

// Terminate runs however the counter ends, err nil if it was stopped.
func (c *Counter) Terminate(ctx context.Context, err error) {
	actor.Log(ctx).Info("counter: ended", "total", c.total, "err", err)
}

// Add adds n to the total. A negative n fails the counter.
func (c *Counter) Add(_ context.Context, n *counterv1.Number) error {
	if n.GetN() < 0 {
		return errors.New("a negative number")
	}
	c.total += n.GetN()
	return nil
}

// Sum adds n, and answers with the new total.
func (c *Counter) Sum(_ context.Context, n *counterv1.Number) (*counterv1.Total, error) {
	c.total += n.GetN()
	return &counterv1.Total{N: c.total}, nil
}

// Start starts the counter on n, under the name "counter", with a
// supervisor that starts a fresh one, from 0, each time it fails.
func Start(n *proc.Node) error {
	_, err := actor.Supervise(n, actor.Spec{
		Strategy: actor.OneForOne,
		Children: []actor.ChildSpec{
			counterv1.CounterChild(func() *Counter { return &Counter{} }),
		},
	})
	return err
}
