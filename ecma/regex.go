// Package ecma provides bounded ECMA-262 regular expressions.
package ecma

import (
	"errors"
	"time"

	"github.com/faustbrian/go-json-schema/v3/internal/budget"
	"github.com/faustbrian/go-json-schema/v3/internal/profile"

	"github.com/dlclark/regexp2/v2"
)

// Engine selects ECMAScript and Unicode matching using regexp2. Pass this
// to jsonschema.NewCompiler for the pattern semantics of v2. Each compiled
// expression has independent backtracking and match-time limits.
func Engine() profile.Engine {
	return profile.New(compile, true)
}

func compile(expression string, backtrackingLimit, matchMilliseconds int) (profile.Matcher, error) {
	compiled, err := compilePattern(expression, backtrackingLimit, matchMilliseconds)
	if err != nil {
		return nil, err
	}
	return compiled.matchString, nil
}

type compiledPattern struct {
	compiled          *regexp2.Regexp
	backtrackingLimit int
	matchMilliseconds int
}

// compilePattern sets per-expression stack and duration bounds before publication.
func compilePattern(pattern string, backtrackingLimit, matchMilliseconds int) (*compiledPattern, error) {
	compiled, err := regexp2.Compile(
		pattern,
		regexp2.ECMAScript|regexp2.Unicode,
		regexp2.OptionMaxBacktrackingStackSize(backtrackingLimit),
	)
	if err != nil {
		return nil, err
	}
	compiled.MatchTimeout = time.Duration(matchMilliseconds) * time.Millisecond
	return &compiledPattern{
		compiled:          compiled,
		backtrackingLimit: backtrackingLimit,
		matchMilliseconds: matchMilliseconds,
	}, nil
}

// matchString reports a match or a bounded failure.
// JSONSCHEMA-DEC-011 binds ECMA-262 16th edition to the pinned regexp2
// ECMAScript+Unicode engine. Matching has
// engine stack/time guards, not a context-interruptible call. Replace its
// input-bearing errors with typed limits; the public match-limit tests cover both paths.
func (pattern *compiledPattern) matchString(value string) (bool, error) {
	matched, err := pattern.compiled.MatchString(value)
	if err == nil {
		return matched, nil
	}
	if errors.Is(err, regexp2.ErrBacktrackingStackLimit) {
		return false, &budget.LimitError{
			Resource: "regular expression backtracking",
			Limit:    pattern.backtrackingLimit,
		}
	}
	return false, &budget.LimitError{
		Resource: "regular expression match milliseconds",
		Limit:    pattern.matchMilliseconds,
	}
}
