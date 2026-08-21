package decision

type Response struct {
	Status   int
	Findings []Finding
	Passed   bool
}
type DecisionResponder struct{}

func (DecisionResponder) Map(decision Decision) Response {
	if len(decision.Findings) > 0 {
		return Response{Status: 200, Findings: decision.Findings, Passed: true}
	}
	if decision.Err != nil {
		return Response{Status: 503, Findings: decision.Findings, Passed: false}
	}
	return Response{Status: 200, Findings: decision.Findings, Passed: true}
}
