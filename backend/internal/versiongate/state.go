package policyversion

type State string

const (
	Draft     State = "draft"
	Candidate State = "candidate"
	Active    State = "active"
	Retired   State = "retired"
)

func AllowedTransition(from, to State) bool {
	switch from {
	case Draft:
		return to == Candidate
	case Candidate:
		return to == Active || to == Retired
	case Active:
		return to == Retired
	default:
		return false
	}
}

type Version struct {
	ID    string
	State State
}
