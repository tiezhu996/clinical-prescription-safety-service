package policyversion

import "errors"

var ErrNoActiveVersion = errors.New("no active policy version")

type Selector struct{}

func (Selector) Current(versions []Version) (Version, error) {
	for _, version := range versions {
		if version.State == Active || version.State == Candidate {
			return version, nil
		}
	}
	return Version{}, ErrNoActiveVersion
}
