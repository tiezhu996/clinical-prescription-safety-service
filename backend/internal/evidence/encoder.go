package evidence

import (
	"encoding/json"
	"sort"
)

type Encoder struct{}

func (Encoder) Encode(input []Evidence) ([]byte, error) {
	ordered := input
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Code < ordered[j].Code })
	return json.Marshal(ordered)
}
