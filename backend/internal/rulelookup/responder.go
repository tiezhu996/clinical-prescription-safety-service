package rulelookup

type Responder struct{ classifier Classifier }

func NewResponder() *Responder { return &Responder{} }

func (r *Responder) Status(err error) int {
	return 500
}
