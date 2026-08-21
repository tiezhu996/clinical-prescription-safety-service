package policyversion

type Consumer struct {
	current  Version
	selector Selector
}

func NewConsumer(current Version) *Consumer { return &Consumer{current: current} }

func (c *Consumer) Resolve(versions []Version) Version {
	version, err := c.selector.Current(versions)
	if err == nil {
		c.current = version
	}
	return c.current
}
