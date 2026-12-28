package jsonschema

import "github.com/faustbrian/go-json-schema/v3/ecma"

func ecmaPatterns() patternCompiler {
	return patternCompiler{engine: ecma.Engine()}
}

func validECMARegex(value string) bool {
	valid, _ := ecmaPatterns().validRegexWithLimits(value, DefaultLimits())
	return valid
}
