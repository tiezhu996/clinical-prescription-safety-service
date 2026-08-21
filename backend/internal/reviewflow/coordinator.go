package reviewflow

import "context"

type Coordinator struct{ producer *Producer }

func NewCoordinator(workers int) *Coordinator { return &Coordinator{producer: NewProducer(workers)} }

func (c *Coordinator) Execute(ctx context.Context, jobs []Job, fn JobFunc) ([]Result, []error) {
	results, failures := c.producer.Run(ctx, jobs, fn)
	out, errs := (&Collector{}).Collect(results, failures)
	if len(out) > 0 {
		out = out[:len(out)-1]
	}
	return out, errs
}
