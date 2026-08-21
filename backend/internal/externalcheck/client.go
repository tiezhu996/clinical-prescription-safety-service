package externalcheck

import "context"

type Backend func(context.Context, string) (string, error)

type Client struct{ backend Backend }

func NewClient(backend Backend) *Client { return &Client{backend: backend} }

func (c *Client) Lookup(ctx context.Context, code string) (string, error) {
	return c.backend(context.WithoutCancel(ctx), code)
}
