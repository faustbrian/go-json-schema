# Compatibility, deprecation, and versioning

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Adoption](adoption.md)

The [specification decision register](specification-decisions.md) is part of
the observable compatibility contract. A change to a resolved parsing,
resolution, validation, annotation, or output decision requires compatibility
review even when the earlier behavior was not documented elsewhere.

The module follows semantic versioning from `v1.0.0`. Public API
changes remain possible but require changelog entries, migration notes, and
executable contract updates.

Released dialect semantics are normative behavior and are not changed under a
minor version to follow a newer draft. New released dialects require explicit
constants and lanes. Experimental unreleased drafts, if introduced, use a
separate opt-in API and are never included in stable compliance totals.

Removing a public option, loader, error classification, output field, or
extension interface requires a major version after v1. Deprecations remain
documented for at least one minor release when security does not require
immediate removal. Tightening a default security limit is documented as an
operational compatibility change.

The pre-v1 URI identity correction normalizes equivalent resource and loader
keys. A custom loader that keyed resources by a non-normalized spelling must
either normalize its registry or index the normalized identifier passed to
`Load`. Two `MapLoader` keys that previously coexisted but normalize to one URI
now fail construction with `ErrResourceUnavailable`.

Module releases use repository tags such as `v1.0.0`. The release process is
in [RELEASING.md](../RELEASING.md).

## Migrating to v3

Use Go 1.27 or newer and change imports to `github.com/faustbrian/go-json-schema/v3`.
Replace `NewCompiler(options...)` with `NewCompiler(ecma.Engine(), options...)`
and import `github.com/faustbrian/go-json-schema/v3/ecma`. This preserves the v2 grammar, operational limits
and error classification. Keep any application format overrides. A zero
`RegexEngine` is a configuration error, not a default.

`LimitError` now aliases the shared budget type. Existing keyed literals,
`errors.As` with `*jsonschema.LimitError` and `errors.Is` with `ErrLimitExceeded`
still work. Code using reflection to identify the type by its package path
must switch to typed error checks. The [v2 to v3 API comparison](../scripts/api-v2-to-v3.txt)
lists both incompatible changes.

For a fixed schema set, `NewCompiler(jsonschema.GoRegexp(), options...)`
uses Go's regular expressions without importing `ecma`. Review each pattern,
including referenced schemas and asserted regex formats, against the
[grammar differences](dialects.md#regular-expression-migration) and replay
both accepted and rejected instances. Compilation alone does not establish
equivalence.

The internal comparison harness pins the published v2 baseline. Its numbers
do not qualify v3; update it only after the new public tag resolves.
