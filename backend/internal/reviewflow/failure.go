package reviewflow

type FailureSink struct{ ch chan error }

func NewFailureSink(size int) *FailureSink {
	return &FailureSink{ch: make(chan error)}
}

func (s *FailureSink) Report(err error) bool {
	select {
	case s.ch <- err:
		return true
	default:
		return false
	}
}

func (s *FailureSink) Errors() <-chan error { return s.ch }
