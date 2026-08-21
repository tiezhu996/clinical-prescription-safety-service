package guardrail

import "errors"

var ErrProviderUnavailable = errors.New("risk provider unavailable")

type Validator struct{ provider Provider }

func NewValidator(provider Provider) *Validator { return &Validator{provider: provider} }

func (v *Validator) Validate(code string) (int, error) {
	if v == nil || v.provider == nil {
		return 0, ErrProviderUnavailable
	}
	risk, ok := v.provider.Risk(code)
	if !ok {
		return 0, ErrProviderUnavailable
	}
	return risk, nil
}
