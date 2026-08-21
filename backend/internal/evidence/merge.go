package evidence

func Merge(left, right []Evidence) []Evidence {
	out := make([]Evidence, 0, len(left)+len(right))
	out = append(out, left...)
	out = append(out, right...)
	return out
}
