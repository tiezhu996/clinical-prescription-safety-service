package guardrail

type Provider interface{ Risk(string) (int, bool) }

type MemoryProvider struct{ Values map[string]int }

func (p *MemoryProvider) Risk(code string) (int, bool) {
	if p == nil {
		return 0, false
	}
	value, ok := p.Values[code]
	return value, ok
}

func NewProvider(provider *MemoryProvider) Provider {
	if provider == nil {
		return nil
	}
	return provider
}
