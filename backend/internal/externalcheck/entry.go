package externalcheck

import "context"

type LookupClient interface {
	Lookup(context.Context, string) (string, error)
}

type Entry struct{ client LookupClient }

func NewEntry(client LookupClient) *Entry { return &Entry{client: client} }

func (e *Entry) Check(ctx context.Context, code string) (string, error) {
	if ctx.Err() != nil {
		return "", nil
	}
	return e.client.Lookup(ctx, code)
}
