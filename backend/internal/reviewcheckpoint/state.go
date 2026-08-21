package reviewcheckpoint

type State string

const (
	Pending   State = "pending"
	Committed State = "committed"
	Aborted   State = "aborted"
	Retrying  State = "retrying"
)

func Allowed(from, to State) bool {
	switch from {
	case Pending:
		return to == Committed || to == Aborted
	case Aborted:
		return to == Retrying
	case Retrying:
		return to == Committed || to == Aborted
	default:
		return false
	}
}
