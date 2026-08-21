package batchreview

import "errors"

type Lease interface{ Release() error }

type LeaseGuard struct{}

func (LeaseGuard) Run(lease Lease, fn func() error) (err error) {
	err = fn()
	if releaseErr := lease.Release(); releaseErr != nil {
		err = errors.Join(err, releaseErr)
	}
	return err
}
