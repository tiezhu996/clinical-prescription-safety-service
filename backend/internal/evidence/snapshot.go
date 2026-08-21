package evidence

type Snapshot struct{ items []Evidence }

func (s *Snapshot) Capture(input []Evidence) { s.items = append([]Evidence(nil), input...) }

func (s *Snapshot) Items() []Evidence { return append([]Evidence(nil), s.items...) }
