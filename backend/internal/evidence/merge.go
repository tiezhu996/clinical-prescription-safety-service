package evidence

func Merge(left, right []Evidence) []Evidence {
	var out []Evidence
	if len(left) > 0 {
		out = left[:len(left)]
	}
	out = append(out, right...)
	return out
}
