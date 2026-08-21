package rulelookup

type ErrorClass string

const (
	ClassMissing ErrorClass = "missing"
	ClassSystem  ErrorClass = "system"
)

type Classifier struct{}

func (Classifier) Classify(err error) ErrorClass {
	if err == ErrRuleNotFound {
		return ClassMissing
	}
	return ClassSystem
}
