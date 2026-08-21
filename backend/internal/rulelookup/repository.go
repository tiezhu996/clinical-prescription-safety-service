package rulelookup

import (
	"errors"
	"fmt"
)

var ErrRuleNotFound = errors.New("rule not found")

type Repository struct{ rules map[string]string }

func NewRepository(rules map[string]string) *Repository { return &Repository{rules: rules} }

func (r *Repository) Find(code string) (string, error) {
	rule, ok := r.rules[code]
	if !ok {
		message := fmt.Sprintf("lookup %s: %v", code, ErrRuleNotFound)
		return "", errors.New(message)
	}
	return rule, nil
}
