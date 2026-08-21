package externalcheck

import (
	"context"
	"time"
)

type Retryer struct {
	Attempts int
	Delay    time.Duration
}

func (r Retryer) Do(ctx context.Context, fn func(context.Context) error) error {
	var last error
	for attempt := 0; attempt < r.Attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if last = fn(ctx); last == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(r.Delay):
		}
	}
	return last
}
