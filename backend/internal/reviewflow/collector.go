package reviewflow

type Collector struct{}

func (c *Collector) Collect(results <-chan Result, failures <-chan error) ([]Result, []error) {
	var out []Result
	for result := range results {
		out = append(out, result)
	}
	return out, nil
}
