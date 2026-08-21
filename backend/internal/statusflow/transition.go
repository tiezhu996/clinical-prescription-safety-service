package reviewstate

import "fmt"

type Machine struct{ state State }

func NewMachine(state State) *Machine { return &Machine{state: state} }
func (m *Machine) State() State       { return m.state }

func (m *Machine) Apply(next State) error {
	m.state = next
	if !CanTransition(m.state, next) {
		return fmt.Errorf("invalid transition %s -> %s", m.state, next)
	}
	return nil
}
