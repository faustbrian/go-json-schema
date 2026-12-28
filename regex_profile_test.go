package jsonschema_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	jsonschema "github.com/faustbrian/go-json-schema/v3"
	"github.com/faustbrian/go-json-schema/v3/ecma"
)

func TestRegexEngineMustBeChosen(t *testing.T) {
	t.Parallel()
	var engine jsonschema.RegexEngine
	if compiler, err := jsonschema.NewCompiler(engine); compiler != nil || !errors.Is(err, jsonschema.ErrInvalidSchema) {
		t.Fatalf("unconfigured engine unexpectedly usable: %v", err)
	}
}

func TestGoRegexpFrozenPatterns(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	compiler, err := jsonschema.NewCompiler(jsonschema.GoRegexp(), jsonschema.WithFormatAssertion())
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		pattern, accept, reject string
	}{
		{`^\u0041\u0062$`, "Ab", "AB"},
		{`^\\u0041$`, `\u0041`, "A"},
		{`^\Q\u0041\E$`, `\u0041`, `\x{0041}`},
		{`^\Q\u0041\E\u0042$`, `\u0041B`, `\u0041\u0042`},
		{`^\Q\u0041`, `\u0041`, "A"},
		{`^[A-Za-z0-9][A-Za-z0-9._:-]*$`, "label:A-1", "label\n"},
		{`^[^/\\\u0000-\u001F\u007F]+\.pdf$`, "lähete.pdf", `x\y.pdf`},
		{`^[A-Z]{3}$`, "EUR", "Eur"},
	} {
		p, err := json.Marshal(test.pattern)
		if err != nil {
			t.Fatal(err)
		}
		schema, err := compiler.Compile(ctx, []byte(`{"type":"string","pattern":`+string(p)+`}`))
		if err != nil {
			t.Fatalf("compile %s: %v", test.pattern, err)
		}
		for _, value := range []string{test.accept, test.reject} {
			raw, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			result, err := schema.Validate(ctx, raw)
			if err != nil || result.Valid != (value == test.accept) {
				t.Fatalf("%s %q: %+v %v", test.pattern, value, result, err)
			}
		}
	}
}

func TestRegexEngineDoesNotFallBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	root, err := jsonschema.NewCompiler(ecma.Engine(), jsonschema.WithFormatAssertion())
	if err != nil {
		t.Fatal(err)
	}
	bounded, err := jsonschema.NewCompiler(jsonschema.GoRegexp(), jsonschema.WithFormatAssertion())
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range []struct {
		schema, accept, reject string
	}{
		{`{"pattern":"a(?=b)"}`, `"ab"`, `"ac"`},
		{`{"patternProperties":{"a(?=b)":false}}`, `{"ac":1}`, `{"ab":true}`},
	} {
		if _, err := bounded.Compile(ctx, []byte(example.schema)); !errors.Is(err, jsonschema.ErrInvalidSchema) {
			t.Fatalf("portable pattern: %v", err)
		}
		schema, err := root.Compile(ctx, []byte(example.schema))
		if err != nil {
			t.Fatalf("original ECMA compiler: %v", err)
		}
		for _, instance := range []string{example.accept, example.reject} {
			result, err := schema.Validate(ctx, []byte(instance))
			if err != nil || result.Valid != (instance == example.accept) {
				t.Fatalf("ECMA %s: %+v %v", instance, result, err)
			}
		}
	}
}

func TestAssertedRegexFormatUsesTheSelectedEngine(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, tc := range []struct {
		engine jsonschema.RegexEngine
		valid  bool
	}{
		{jsonschema.GoRegexp(), false},
		{ecma.Engine(), true},
	} {
		compiler, err := jsonschema.NewCompiler(tc.engine, jsonschema.WithFormatAssertion())
		if err != nil {
			t.Fatal(err)
		}
		schema, err := compiler.Compile(ctx, []byte(`{"format":"regex"}`))
		if err != nil {
			t.Fatal(err)
		}
		for _, expression := range []string{"(?=ab)a", "(x)\\1"} {
			raw, encodeErr := json.Marshal(expression)
			if encodeErr != nil {
				t.Fatal(encodeErr)
			}
			result, evalErr := schema.Validate(ctx, raw)
			if evalErr != nil || result.Valid != tc.valid {
				t.Fatalf("regex %q: valid=%t, want %t; err=%v", expression, result.Valid, tc.valid, evalErr)
			}
		}
	}
}
