package evidence

type Evidence struct {
	Code   string
	Active bool
}

func FilterActive(input []Evidence) []Evidence {
	out := input[:0]
	for _, item := range input {
		if item.Active {
			out = append(out, item)
		}
	}
	return out
}
