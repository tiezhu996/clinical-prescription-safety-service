package reviewstate

type Projection struct{}

func (Projection) InProgress(state State) bool {
	return state == Queued || state == Reviewing || state == Retrying
}
