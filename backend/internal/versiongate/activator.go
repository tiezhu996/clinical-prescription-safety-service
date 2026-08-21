package policyversion

import (
	"fmt"
	"sync"
)

type Activator struct {
	mu       sync.Mutex
	versions []Version
}

func NewActivator(versions []Version) *Activator {
	return &Activator{versions: append([]Version(nil), versions...)}
}

func (a *Activator) Activate(id string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	target := -1
	for index := range a.versions {
		if a.versions[index].ID == id {
			target = index
		}
	}
	if target < 0 || !AllowedTransition(a.versions[target].State, Active) {
		return fmt.Errorf("version %s cannot activate", id)
	}
	for index := range a.versions {
		if a.versions[index].State == Active && index != target {
			a.versions[index].State = Retired
		}
	}
	a.versions[target].State = Active
	return nil
}

func (a *Activator) Versions() []Version {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]Version(nil), a.versions...)
}
