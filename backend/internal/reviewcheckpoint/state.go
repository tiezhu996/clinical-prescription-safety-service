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
		// An aborted checkpoint may be revived into the retrying flow so
		// failed work can be re-driven instead of being stuck.
		return to == Retrying
	case Retrying:
		return to == Committed || to == Aborted
	default:
		return false
	}
}
