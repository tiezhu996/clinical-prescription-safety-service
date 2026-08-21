package rulelookup

type Responder struct{ classifier Classifier }

func NewResponder() *Responder { return &Responder{} }

func (r *Responder) Status(err error) int {
	if r.classifier.Classify(err) == ClassMissing {
		return 404
	}
	return 500
}
