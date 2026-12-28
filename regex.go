package jsonschema

import (
	"regexp"
	"strings"

	"github.com/faustbrian/go-json-schema/v3/internal/profile"
)

// RegexEngine selects the immutable pattern grammar for a compiler and every
// resource it loads. Use GoRegexp() for the standard library or ecma.Engine()
// for ECMA-262. There is no implicit default or per-expression fallback.
type RegexEngine = profile.Engine

type matcher = profile.Matcher

type patternCompiler struct{ engine RegexEngine }

func (patterns patternCompiler) compile(expression string, limits Limits) (matcher, error) {
	return profile.Compile(patterns.engine, expression, limits.MaxRegexBacktracking, limits.MaxRegexMatchMilliseconds)
}

// GoRegexp selects Go regular expressions, plus four-digit JSON Schema
// Unicode escapes. Patterns cannot use lookaround or backreferences. Matching
// uses Go's linear-time engine, not the ECMA time and backtracking budgets.
func GoRegexp() RegexEngine {
	return profile.New(compileGoRegexp, false)
}

func compileGoRegexp(expression string, _, _ int) (matcher, error) {
	compiled, err := regexp.Compile(portablePattern(expression))
	if err != nil {
		return nil, err
	}
	return func(subject string) (bool, error) { return compiled.MatchString(subject), nil }, nil
}

// JSON Schema patterns often spell code points as four-digit Unicode escapes.
// Only translate unescaped character escapes. In particular, a literal
// backslash followed by a u must remain literal.
func portablePattern(expression string) string {
	if !strings.Contains(expression, `\u`) {
		return expression
	}
	var converted strings.Builder
	for i := 0; i < len(expression); i++ {
		if expression[i] != '\\' || i+1 == len(expression) {
			converted.WriteByte(expression[i])
			continue
		}
		i++
		if expression[i] == 'Q' {
			// Go treats everything through \E (or the end) as literal text.
			end := strings.Index(expression[i+1:], `\E`)
			if end == -1 {
				converted.WriteString(expression[i-1:])
				break
			}
			converted.WriteString(expression[i-1 : i+end+3])
			i += end + 2
			continue
		}
		if expression[i] == 'u' && i+4 < len(expression) {
			digits := expression[i+1 : i+5]
			if isHex(digits[0]) && isHex(digits[1]) && isHex(digits[2]) && isHex(digits[3]) {
				converted.WriteString(`\x{`)
				converted.WriteString(digits)
				converted.WriteByte('}')
				i += 4
				continue
			}
		}
		converted.WriteByte('\\')
		converted.WriteByte(expression[i])
	}
	return converted.String()
}
