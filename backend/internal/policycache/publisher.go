package policycache

import "sync"

type Publisher struct {
	mu         sync.Mutex
	store      *SnapshotStore
	generation uint64
}

func NewPublisher(store *SnapshotStore) *Publisher { return &Publisher{store: store} }

func (p *Publisher) Publish(rules map[string][]string) uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.store.Replace(rules)
	p.generation++
	return p.generation
}
