package reviewstate

type Projection struct{}

func (Projection) InProgress(state State) bool {
	switch state {
	case Queued, Reviewing:
		return true
	default:
		return false
	}
}
