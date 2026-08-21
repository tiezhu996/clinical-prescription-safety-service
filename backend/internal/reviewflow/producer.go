package reviewflow

import (
	"context"
	"sync"
)

type Job struct{ ID int }
type Result struct{ ID int }
type JobFunc func(context.Context, Job) (Result, error)

type Producer struct{ workers int }

func NewProducer(workers int) *Producer { return &Producer{workers: workers} }

func (p *Producer) Run(ctx context.Context, jobs []Job, fn JobFunc) (<-chan Result, <-chan error) {
	results := make(chan Result, len(jobs))
	failures := make(chan error, len(jobs))
	queue := make(chan Job)
	var wg sync.WaitGroup
	for n := 0; n < p.workers; n++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range queue {
				result, err := fn(ctx, job)
				if err != nil {
					failures <- err
					continue
				}
				results <- result
			}
		}()
	}
	go func() {
		defer close(queue)
		for _, job := range jobs {
			select {
			case queue <- job:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() { wg.Wait(); close(results); close(failures) }()
	return results, failures
}
