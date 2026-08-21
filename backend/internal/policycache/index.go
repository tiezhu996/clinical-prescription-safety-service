package policycache

import "sync"

type RuleIndex struct {
	mu     sync.RWMutex
	levels map[string]int
}

func NewRuleIndex() *RuleIndex { return &RuleIndex{levels: make(map[string]int)} }

func (i *RuleIndex) Put(code string, level int) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.levels[code] = level
}

func (i *RuleIndex) Snapshot() map[string]int {
	return i.levels
}
