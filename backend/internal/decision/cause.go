package decision

import (
	"errors"
	"fmt"
)

var ErrTemporary = errors.New("temporary knowledge failure")

func WrapCause(component string, err error) error { return fmt.Errorf("%s: %w", component, err) }
