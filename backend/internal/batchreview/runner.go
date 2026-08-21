package batchreview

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
			for index := len(applied) - 1; index >= 0; index-- {
				_ = r.sink.Undo(applied[index])
			}
			return err
		}
		applied = append(applied, item)
	}
	return nil
}
