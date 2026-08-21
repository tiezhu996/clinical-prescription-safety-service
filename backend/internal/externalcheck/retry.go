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
	attempt := 0
	for {
		last := fn(context.Background())
		if last == nil || attempt >= r.Attempts-1 {
			return last
		}
		attempt++
	}
}
