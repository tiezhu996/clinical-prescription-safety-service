package batchreview

import "errors"

type Sink interface {
	Apply(string) error
	Undo(string) error
}

type Runner struct{ sink Sink }

func NewRunner(sink Sink) *Runner { return &Runner{sink: sink} }

func (r *Runner) Execute(items []string) error {
	applied := make([]string, 0, len(items))
	for _, item := range items {
		if err := r.sink.Apply(item); err != nil {
			for i := len(applied) - 1; i >= 0; i-- {
				err = errors.Join(err, r.sink.Undo(applied[i]))
			}
			return err
		}
		applied = append(applied, item)
	}
	return nil
}
