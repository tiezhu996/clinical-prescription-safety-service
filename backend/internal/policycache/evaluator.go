package policycache

type Evaluator struct{ store *SnapshotStore }

func NewEvaluator(store *SnapshotStore) *Evaluator { return &Evaluator{store: store} }

func (e *Evaluator) Evaluate(codes []string) []string {
	snapshot := e.store.Load()
	result := make([]string, 0, len(codes))
	for _, code := range codes {
		result = append(result, snapshot[code]...)
	}
	return result
}
