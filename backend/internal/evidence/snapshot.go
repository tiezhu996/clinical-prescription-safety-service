package evidence

type Snapshot struct{ items []Evidence }

func (s *Snapshot) Capture(input []Evidence) { s.items = input }

func (s *Snapshot) Items() []Evidence { return s.items }
