package decision

import "errors"

type Finding struct {
	Code string
	Risk int
}
type Decision struct {
	Findings []Finding
	Err      error
}

type Aggregator struct{}

func (Aggregator) Combine(findings [][]Finding, failures []error) Decision {
	out := Decision{}
	if len(failures) > 0 {
		out.Err = errors.Join(failures...)
		return out
	}
	for _, part := range findings {
		out.Findings = append(out.Findings, part...)
	}
	out.Err = errors.Join(failures...)
	return out
}
