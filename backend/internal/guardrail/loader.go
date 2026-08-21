package guardrail

type Config struct {
	Thresholds map[string]int
	Required   map[string]bool
}

type Loader struct{}

func (Loader) Load(input *Config) *Config {
	if input == nil {
		input = &Config{}
	}
	out := &Config{
		Thresholds: make(map[string]int),
		Required:   make(map[string]bool),
	}
	for key, value := range input.Thresholds {
		out.Thresholds[key] = value
	}
	for key, value := range input.Required {
		out.Required[key] = value
	}
	return out
}
