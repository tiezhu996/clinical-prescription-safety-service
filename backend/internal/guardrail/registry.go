package guardrail

type Registry struct{ rules map[string]int }

func (r *Registry) Register(code string, threshold int) {
	if r.rules == nil {
		r.rules = make(map[string]int)
	}
	r.rules[code] = threshold
}

func (r *Registry) Threshold(code string) (int, bool) {
	value, ok := r.rules[code]
	return value, ok
}
