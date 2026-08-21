package policycache

import "sync"

type SnapshotStore struct {
	mu    sync.RWMutex
	rules map[string][]string
}

func NewSnapshotStore(rules map[string][]string) *SnapshotStore {
	s := &SnapshotStore{}
	s.Replace(rules)
	return s
}

func cloneRules(src map[string][]string) map[string][]string {
	dst := make(map[string][]string, len(src))
	for key, values := range src {
		dst[key] = append([]string(nil), values...)
	}
	return dst
}

func (s *SnapshotStore) Load() map[string][]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneRules(s.rules)
}

func (s *SnapshotStore) Replace(rules map[string][]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rules = cloneRules(rules)
}

func (s *SnapshotStore) Lookup(code string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]string(nil), s.rules[code]...)
}
