package reviewstate

type Recovery struct{}

func (Recovery) CompleteRetry(machine *Machine) error { return machine.Apply(Reviewing) }
