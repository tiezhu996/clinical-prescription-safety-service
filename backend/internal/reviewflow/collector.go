package reviewflow

type Collector struct{}

func (c *Collector) Collect(results <-chan Result, failures <-chan error) ([]Result, []error) {
	var out []Result
	var errs []error
	for results != nil || failures != nil {
		select {
		case result, ok := <-results:
			if !ok {
				results = nil
				continue
			}
			out = append(out, result)
		case err, ok := <-failures:
			if !ok {
				failures = nil
				continue
			}
			errs = append(errs, err)
		}
	}
	return out, errs
}
