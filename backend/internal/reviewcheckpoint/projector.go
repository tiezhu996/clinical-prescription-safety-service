package reviewcheckpoint

func Visible(entries []Entry) []Entry {
	out := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		if entry.State == Committed || entry.State == Retrying {
			out = append(out, entry)
		}
	}
	return out
}
