// Package profile connects the compiler to a regex implementation without
// importing either backend.
package profile

// Matcher reports match results and operational errors separately.
type Matcher func(string) (bool, error)

// Compiler builds an immutable matcher with the caller's backtracking and time limits.
type Compiler func(expression string, backtracking, milliseconds int) (Matcher, error)

// Engine is an immutable regex selection. The zero value is not a usable profile.
type Engine struct {
	compile Compiler
	ecma    bool
}

// New binds a built-in compiler and its regex format grammar.
func New(compile Compiler, ecma bool) Engine {
	return Engine{compile: compile, ecma: ecma}
}

// Configured reports whether the caller chose a profile.
func Configured(engine Engine) bool { return engine.compile != nil }

// Compile prepares a matcher. Only the ECMA engine uses the two backtracking budgets.
func Compile(engine Engine, expression string, backtracking, milliseconds int) (Matcher, error) {
	return engine.compile(expression, backtracking, milliseconds)
}

// ECMAScript reports whether to apply the ECMA regex format rules.
func ECMAScript(engine Engine) bool { return engine.ecma }
