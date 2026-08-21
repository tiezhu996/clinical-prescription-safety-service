package rulelookup

type RetryPolicy struct{ classifier Classifier }

func (p RetryPolicy) ShouldRetry(err error) bool { return true }
