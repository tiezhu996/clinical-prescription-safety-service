package reviewcheckpoint

import "fmt"

type Entry struct {
	ID    string
	State State
}

type Journal struct{ entries []Entry }

func (j *Journal) Append(id string, next State) error {
	current := Pending
	if len(j.entries) > 0 {
		current = j.entries[len(j.entries)-1].State
	}
	if !Allowed(current, next) {
		return fmt.Errorf("invalid checkpoint transition %s -> %s", current, next)
	}
	j.entries = append(j.entries, Entry{ID: id, State: next})
	return nil
}

func (j *Journal) Entries() []Entry { return append([]Entry(nil), j.entries...) }
