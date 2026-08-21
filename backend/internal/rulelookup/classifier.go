package rulelookup

import "errors"

type ErrorClass string

const (
	ClassMissing ErrorClass = "missing"
	ClassSystem  ErrorClass = "system"
)

type Classifier struct{}

func (Classifier) Classify(err error) ErrorClass {
	if errors.Is(err, ErrRuleNotFound) {
		return ClassMissing
	}
	return ClassSystem
}
