package policycache

type Evaluator struct{ store *SnapshotStore }

func NewEvaluator(store *SnapshotStore) *Evaluator { return &Evaluator{store: store} }

func (e *Evaluator) Evaluate(codes []string) []string {
	if len(codes) == 0 {
		return nil
	}
	return e.store.Lookup(codes[0])
}
