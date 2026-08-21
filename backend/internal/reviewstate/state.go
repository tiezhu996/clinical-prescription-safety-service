package reviewstate

type State string

const (
	Queued    State = "queued"
	Reviewing State = "reviewing"
	Retrying  State = "retrying"
	Passed    State = "passed"
	Failed    State = "failed"
)

var transitions = map[State]map[State]bool{
	Queued:    {Reviewing: true},
	Reviewing: {Retrying: true, Passed: true, Failed: true},
	Retrying:  {Reviewing: true, Passed: true, Failed: true},
}

func CanTransition(from, to State) bool { return transitions[from][to] }
