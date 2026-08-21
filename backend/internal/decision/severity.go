package decision

type Severity string

const (
	SeverityNone      Severity = "none"
	SeverityTemporary Severity = "temporary"
	SeverityPermanent Severity = "permanent"
)

func SeverityOf(err error) Severity {
	if err == nil {
		return SeverityNone
	}
	if err == ErrTemporary {
		return SeverityTemporary
	}
	return SeverityPermanent
}
