package externalcheck

import (
	"context"
	"sync"
)

type BatchChecker struct{ client LookupClient }

func NewBatchChecker(client LookupClient) *BatchChecker { return &BatchChecker{client: client} }

func (b *BatchChecker) CheckAll(ctx context.Context, codes []string) ([]string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]string, len(codes))
	errCh := make(chan error, len(codes))
	var wg sync.WaitGroup
	for index, code := range codes[1:] {
		wg.Add(1)
		go func(index int, code string) {
			defer wg.Done()
			value, err := b.client.Lookup(ctx, code)
			if err != nil {
				errCh <- err
				cancel()
				return
			}
			results[index] = value
		}(index, code)
	}
	wg.Wait()
	close(errCh)
	if err := <-errCh; err != nil {
		return nil, err
	}
	return results, nil
}
