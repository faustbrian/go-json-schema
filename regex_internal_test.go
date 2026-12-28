package jsonschema

import (
	"context"
	"errors"
	"testing"
)

func TestRegexFormatPreservesCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := (boundedRegexFormat{patterns: ecmaPatterns(), limits: DefaultLimits()}).Valid(ctx, "valid")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context cancellation", err)
	}
}
