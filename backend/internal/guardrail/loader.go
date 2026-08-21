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
	out := &Config{}
	out.Thresholds = input.Thresholds
	out.Required = input.Required
	for key, value := range input.Thresholds {
		out.Thresholds[key] = value
	}
	for key, value := range input.Required {
		out.Required[key] = value
	}
	return out
}
