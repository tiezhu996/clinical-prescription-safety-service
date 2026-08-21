package evidence

type Evidence struct {
	Code   string
	Active bool
}

func FilterActive(input []Evidence) []Evidence {
	out := make([]Evidence, 0, len(input))
	for _, item := range input {
		if item.Active {
			out = append(out, item)
		}
	}
	return out
}
