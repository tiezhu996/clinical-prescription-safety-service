package reviewflow

type FailureSink struct{ ch chan error }

func NewFailureSink(size int) *FailureSink {
	if size < 1 {
		size = 1
	}
	return &FailureSink{ch: make(chan error, size)}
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
