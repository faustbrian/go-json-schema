package ecma

import (
	"testing"
	"time"
)

func TestRegexDeadlineUsesMilliseconds(t *testing.T) {
	t.Parallel()

	pattern, err := compilePattern("x", 100_000, 7)
	if err != nil {
		t.Fatal(err)
	}
	if pattern.compiled.MatchTimeout != 7*time.Millisecond {
		t.Fatalf("got %s, want 7ms", pattern.compiled.MatchTimeout)
	}
}
