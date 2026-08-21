package reviewcheckpoint

func Recover(entries []Entry) (Entry, bool) {
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].State == Committed {
			return entries[i], true
		}
	}
	return Entry{}, false
}
