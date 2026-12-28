// Package budget classifies bounded work shared by validation and pattern engines.
package budget

import (
	"errors"
	"fmt"
)

// ErrLimitExceeded identifies an exhausted resource budget.
var ErrLimitExceeded = errors.New("resource limit exceeded")

// LimitError reports which deterministic work budget was exhausted.
type LimitError struct {
	// Resource names the exhausted budget, not the offending input value.
	Resource string
	// Limit is the configured bound for that resource.
	Limit int
}

// Error implements error.
func (err *LimitError) Error() string {
	return fmt.Sprintf("%v: %s exceeds %d", ErrLimitExceeded, err.Resource, err.Limit)
}

// Unwrap classifies the error as ErrLimitExceeded.
func (err *LimitError) Unwrap() error {
	return ErrLimitExceeded
}
