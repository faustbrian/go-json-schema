# Changelog

All notable changes will be documented here. The project follows Keep a
Changelog structure and semantic versioning after v1.

## Unreleased

## 3.0.0 - 2026-12-28

### Breaking

- Use `github.com/faustbrian/go-json-schema/v3` and pass a regex engine first to `NewCompiler`.
  Import `github.com/faustbrian/go-json-schema/v3/ecma` and pass `ecma.Engine()` for v2 validation
  semantics. `jsonschema.GoRegexp()` uses Go syntax with four-digit Unicode
  escapes for reviewed schemas and does not link regexp2. See the
  [migration guide](docs/versioning.md#migrating-to-v3).
- `LimitError` now aliases the shared budget type. Typed error checks still
  work, but reflection reports a different package path. Use
  `errors.As` with `*jsonschema.LimitError` instead of checking that path.

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus the existing conformance and documentation
  checks. The repository no longer depends on go-library-tools;
  `.golib.yaml`, `modules.json`, `packages.json`, the Makefiles, the cspell
  setup, the API text baseline and the `.verification` evidence are removed.

## 2.0.2 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## [2.0.1] - 2026-10-13

### Fixed

- Redact URI user information, query and fragment components across reference,
  resource parsing, dialect and vocabulary diagnostics without losing typed
  error classifications.
- Preserve explicit-null annotations on the wire while keeping their nil Go
  values, and avoid duplicate null units in verbose output.
- Reject unsupported formats when a required assertion vocabulary mandates
  support, restoring JSONSCHEMA-DEC-003. Application opt-in and optional
  vocabulary declarations retain unknown-format annotation behavior; registered
  custom formats remain supported.
- Exclude duplicate JSON names, including escaped aliases and nested objects,
  from raw/value agreement fuzzing without masking other parser disagreements.

### Comparison module

- Adopt public v2.0.0 in the internal comparison module and verify the
  released Unicode and URI-template grammar alongside maintained peers.
  Record current observations separately, preserving earlier evidence
  and benchmark measurements. The root runtime and release are unchanged.

### Documentation

- Clarify schema/callback ownership, cooperative cancellation, budget admission
  timing and diagnostic boundaries; document raw-reference error and null
  annotation wire limitations without changing runtime or protocol policy.
### Maintenance

- Adopt bounded selected verification, owned fuzz targets, patched Go 1.27.2
  producers and authenticated shared tooling. Preserve the public Go minimum
  and runtime dependencies; expand dependency-update coverage and local
  contribution guidance without requiring a comparison-module release.

### Source accountability

- [52e76b43](https://github.com/faustbrian/go-json-schema/commit/52e76b4373dedf2dce9bb70cbbb8fc673dd8dbed) — test(comparison): adopt public JSON Schema v2.
- [a232ba62](https://github.com/faustbrian/go-json-schema/commit/a232ba6249e0edb2f69c748265002c6b1cb90251) — ci: declare owned native fuzz targets.
- [0b379ba9](https://github.com/faustbrian/go-json-schema/commit/0b379ba955d471dab7370aeb84e7610437a5308e) — ci: adopt bounded published verification.
- [c4bf322b](https://github.com/faustbrian/go-json-schema/commit/c4bf322bce9db96e0318e37474a60d17838e00d5) — ci: add bounded selected assurance.
- [1fd3f996](https://github.com/faustbrian/go-json-schema/commit/1fd3f99676eac7c023549d5348220e35ab2c9c77) — docs: standardize repository development policy.
- [ef7a8455](https://github.com/faustbrian/go-json-schema/commit/ef7a8455de2ba9f01a09e292603b89889817f6b4) — chore: cover non-Go dependency updates.
- [e0fadd36](https://github.com/faustbrian/go-json-schema/commit/e0fadd36988959a39191f4b216a6c90120106c1f) — chore: pin patched Go build toolchain.
- [fa376a21](https://github.com/faustbrian/go-json-schema/commit/fa376a219063445f0256e4775e33943105d0b457) — chore: adopt supply-chain tooling v2.3.0.
- [31f2c52d](https://github.com/faustbrian/go-json-schema/commit/31f2c52de05c228498ed303e6334c51be1bb2e29) — docs(json-schema): clarify validation boundaries.
- [7e85de68](https://github.com/faustbrian/go-json-schema/commit/7e85de68d44aa50ca9000e22a117e77d266edde1) — chore: enforce source documentation contracts.
- [8d37e61d](https://github.com/faustbrian/go-json-schema/commit/8d37e61d514574aa771542c11b491ca2199bed7c) — docs: improve package adoption navigation.
- [0837218b](https://github.com/faustbrian/go-json-schema/commit/0837218b5811bced1d00ff0e2d35371c987b4ba4) — fix: preserve schema diagnostic and annotation contracts.
- [8338a6ea](https://github.com/faustbrian/go-json-schema/commit/8338a6ea3030260c56a5551cfd0ae0fd231f2ea7) — test: identify synthetic URI redaction fixtures.

## [2.0.0] - 2026-10-08

The notes below were already present in the published v2.0.0 source, where
they remained under Unreleased. They are retained verbatim as historical
major-release notes, not changes introduced by v2.0.1.

### Documentation

- Clarify security support for each module's latest stable major release line
  and link the shared vulnerability-management and coordinated-release policy.

### v2 release preparation

- Prepare `v2.0.0` on main with the `/v2` Go module path and Go 1.27 minimum.
  Update imports and the toolchain when upgrading from v1. The exported API
  remains unchanged; review stored expressions against the ECMAScript
  migration guidance. The cumulative URI-template grammar, Unicode pattern
  and canonical hostname corrections below are included in this new major.
  The internal comparison harness retains its published v1 baseline until
  v2 is publicly available; it does not yet qualify the new major.

Updated decisions for the reviewed official-suite format correction:
- JSONSCHEMA-DEC-003 sha256:b2448b01629f2377811b7878c922c0e84f57df68506d7494297b0149a602bf16
- JSONSCHEMA-DEC-015 sha256:1988cb7c2fcdcad5740b12d3b19e2753f4f5406608afc868705b98e3917f39bc

### Changed

- Reject URI-template expressions combining prefix and explode modifiers,
  while preserving valid modifiers and BMP/supplementary private-use literals.
  Review the next seven-commit official-suite range through `5b0ee161`, with
  all 26 changed-file identities and 15 added format cases. Keep the complete
  corpus pinned at `c0b038ad`; future v1 files remain provenance-only, and
  removed IPvFuture cases do not introduce new rejection behavior.

- Adopt regexp2/v2 v2.8.2 for bounded ECMAScript Unicode patterns and
  asserted regex formats. Support standard Unicode property expressions
  such as `\p{Script=Greek}` and reject formerly accepted nonstandard
  pattern syntax. Review stored expressions before upgrading; see
  [regular-expression migration](docs/dialects.md#regular-expression-migration).

- Adopt x/net v0.59.0 and x/text v0.42.0. Preserve canonical
  supplementary-plane hostname labels through Unicode normalization,
  retaining canonical Punycode rejection and the maintained peer pins.

- Adopt x/net v0.58.0 and x/text v0.41.0 while preserving the public
  format-validation contract. Refresh maintained-peer observations for
  Kaptinlin v0.9.10 with jsonpointer v0.4.28 and URI templates v3.0.2; all
  four minimized policy cases retain their observed outcomes. Keep prior
  decision digests and benchmark measurements intact.
  Updated peer-observation records:
  - JSONSCHEMA-DEC-001 sha256:9d458635b3830ce5b9b122cd4450380ee8117f143b52f59574ed8a4161b8c935
  - JSONSCHEMA-DEC-009 sha256:1dbdbedc0648c98f27028c7c81f715f969722f88a4da73d8c4f93f19692f20ab
  - JSONSCHEMA-DEC-011 sha256:e5a8f5ca34ea17cacbeeaabaaa52347590b53deb8daab06bc00601bbb7e8ae2e

- Refresh maintained-peer observations for the selected JSON Schema
  comparator v6.0.3, retaining the same dialect, duplicate-member and
  regular-expression policy outcomes. Preserve historical benchmark data.
  Updated peer-observation records:
  - JSONSCHEMA-DEC-001 sha256:7fec3c78ed9e8fae3382120a1bf7273f48c13f74120436bad839e203cd39099b
  - JSONSCHEMA-DEC-009 sha256:98fb54946b2540b4aad0b0df07a60966945a08aead278fb2d376120b1d8ef751
  - JSONSCHEMA-DEC-011 sha256:49cf946e63b08a880307165f676ede018b5013c4ad896e557e45eedf067bc677

- Require Go 1.27.0 for development, builds, and downstream consumers.
- Update ecosystem documentation links and module metadata to the released
  `go-library-tools` v1.5.6 protocols-and-descriptions contract.

- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI and immutable
  reusable workflow so published modules resolve from the public proxy before
  bootstrap fallback, preventing false checksum conflicts in comparison gates.
- Link consumer documentation to the v1.4.0 protocols-and-descriptions family
  guidance.

- Verify the eight newly reviewed official-suite format vectors across their
  applicable released dialects, pin the exact upstream range and changed-file
  identities, and record that the review does not repin the complete corpus.
  Updated decisions:
  - JSONSCHEMA-DEC-003 sha256:d34404aa2d58558e1da69c87a0a0aeb1129289e15c4c7b1eb1ef31e8bd8b4060
  - JSONSCHEMA-DEC-015 sha256:87457420272991078cd2e6455e586dcffd861789e54e2949a115eddcd4c54a87

- Pin the next seven-commit official-suite range and all 21 changed-file
  identities, and execute its eight unique behaviors across applicable
  supported released dialects. Existing behavior conforms; future v1 copies
  remain provenance-only, and the complete suite stays pinned at `c0b038ad`.
  Updated decisions:
  - JSONSCHEMA-DEC-003 sha256:bcc1334fbc2e22bbca534f5d0a4f751eb0db23132ffccc0e11570d733e52aeb7
  - JSONSCHEMA-DEC-015 sha256:8e924b89b94907e85f3e31f9bd56465930ad463f8dfd2ca61f840f64a8bdb604

- Reject malformed percent encoding in URI templates, pin the upstream
  one-commit range and all five changed-file identities, and execute its six
  new cases across Drafts 6, 7, 2019-09, and 2020-12. The future v1 copy
  remains provenance-only, and the complete suite stays pinned at `c0b038ad`.
  Updated decisions:
  - JSONSCHEMA-DEC-003 sha256:91d281460355b59735a1ac6befeb10e0caff729534e5edee53f3fa243dff7f98
  - JSONSCHEMA-DEC-015 sha256:9ccb65eb96fb643770aeb7f7ac58beaef9278bd86fd1e8edfbd3c2652aef28f1

- Record the reviewed JSON Schema specification `main` range through
  `4f56a9900674b27804f0ec32e3b7fdfa4efad695` as behavior-neutral for the
  immutable Draft 3 through Draft 2020-12 contracts. The new range contains
  only wording, code-fence, and future-draft example corrections; it changes
  no governed decision, released-dialect source, meta-schema, or output
  contract.

- Publish complete schema-v2 cohesion metadata for the public JSON Schema
  module, plus engineering classification and versioned ecosystem navigation
  for its comparison harness.

- Adopt the checksum-verified `go-library-tools` v1.3.0 CLI, add the local
  `make cohesion` validation entry point, and pin reusable-workflow cohesion
  enforcement to its final immutable revision.

- Adopt the released `go-library-tools` v1.2.0 CLI and immutable merged
  workflow at `1f9629e5f27418600460b55a50a5b2fc81697fab` so local and
  hosted verification enforce the same specification-governance contract.

### Documentation

- Complete the stable-v1 package documentation contract with canonical
  installation, package and harness selection, ownership and lifecycle
  guidance, compiled examples with explicit error handling, actionable support
  and security routes, and root-module release instructions. Bind those
  promises to documentation and API-compatibility checks.

- Add canonical installation and stable-v1 status to the README, and publish
  package-selection metadata for the JSON Schema entry point and its ecosystem
  boundaries.

- Make all 15 entries in the
  [specification decision register](docs/specification-decisions.md)
  machine-auditable with exact authority,
  conformance, fuzz, change-control, and source-monitoring bindings. The
  maintained-peer differential lanes for dialect selection, duplicate JSON
  members, and ECMA-262 regular expressions are assessed with reproducible
  pinned comparisons; the remaining applicable lanes stay explicitly
  unassessed.

  - JSONSCHEMA-DEC-001 sha256:147be7d9160c48ba03e887c03a04022e6c23aded214075338148c08f98d12823
  - JSONSCHEMA-DEC-002 sha256:6210f50357e06748fc6e5b93572ea3ffe0709a0ee47294e3d2f2cbf230d4e0b6
  - JSONSCHEMA-DEC-003 sha256:b55d88fdcaae555feef51f852602384722cd573f251d8ea1b206cb7876daa95f
  - JSONSCHEMA-DEC-004 sha256:029aeea98e782a554e1e3f8c569794a42be1d0f38fb9fede70181df30d437d6d
  - JSONSCHEMA-DEC-005 sha256:1f7d44b92192d7178e257f241deb8913a2b635f6c3f7b37b093a9fdd7be20870
  - JSONSCHEMA-DEC-006 sha256:2c9a0efa21e005b47b0c5127c79b7b5ba0ad93928e967f9a28887916e5d61503
  - JSONSCHEMA-DEC-007 sha256:4e19e022adfe6601d62913e585c55eee3da9a13bda5d09eb0dec02677271cdbb
  - JSONSCHEMA-DEC-008 sha256:3a1485ac1d7c2aa1588a727af61938c8fa40fa81fb09f2f34c4105f863a5f8b9
  - JSONSCHEMA-DEC-009 sha256:02e05d5543725ba19dd7fa92a2f980ead34885c3853fcf2d0d777102c8f2e07b
  - JSONSCHEMA-DEC-010 sha256:a199c275c546249c16b5f589e4fd8f83cefcf0fc5bbe31e50f1ea2e92dc78abf
  - JSONSCHEMA-DEC-011 sha256:e9b1b1947bb158f6e2c420e59a751ecf3e6bf82dd882db7b6be2f61148539b50
  - JSONSCHEMA-DEC-012 sha256:968e55e377d7c6894a75b8f9ffdfb9d83f620f0cc2cea70385e2531e09b9fd9b
  - JSONSCHEMA-DEC-013 sha256:043803367f42b081e6818ceabbcb0da1384736b739fc478af417164612612ea1
  - JSONSCHEMA-DEC-014 sha256:0532c816848d9effab3dac3d59f20bb49042cccf5015b237d7af574106f03d93
  - JSONSCHEMA-DEC-015 sha256:1d253317c7fab90f94846398ab2eed103bec0361e3f5832b72800942e4edbb39

- Link the root README to the normative specification decision register.

- Align maintained documentation with the stable v1 release contract and
  remove obsolete candidate or verdict wording.

- Replace archived monorepo links and completed planning artifacts with a
  standalone documentation index and current repository references.
- Document standalone repository tags instead of the obsolete monorepo tag
  convention.

## 1.0.0 - 2026-08-26

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.
- Align the comparison module with the current standalone root archive
  checksum used by repository-local and CI verification.
- Make CodeQL resolve the comparison module through that same root archive.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link contributors directly to the normative specification decision register.

- Correct stale package, standalone, and authoritative-source links in public
  documentation.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-json-schema` identity while preserving its documented API and behavior.

### Documentation

- Add a machine-validated provenance manifest that binds the official test
  suite, published meta-schemas, and Bowtie interoperability reports to their
  existing checksummed evidence.
- Add an auditable specification-decision register covering dialects,
  vocabularies, annotations, references, exact data-model behavior, secure
  resource loading, output, and optional conformance policy.
- Restrict opt-in content assertion to Draft 7 so Draft 2019-09 and Draft
  2020-12 content annotations cannot change the enclosing validation result.
- Reject literal brackets in URI and IRI paths, queries, and fragments while
  retaining bracketed IP literals in authorities.
- Short-circuit Draft 3 `type` and `disallow` schema alternatives after a
  decisive match so validation and diagnostic output evaluate the same branch.
- Expose official-suite conformance as an explicit repository gate distinct
  from ordinary tests and interoperability harnesses.
- Contain and redact custom keyword compiler, keyword evaluator, and format
  checker panics behind the typed `ErrCallbackPanic` boundary.
- Extend panic containment to resource loaders, supplied filesystems, and
  caller-provided JSON marshalers.
- Redact callback error text while retaining the original error for
  `errors.Is` and `errors.As` inspection.
- Reject malformed and duplicate schema resource identifiers and ambiguous
  duplicate anchors instead of silently ignoring or overwriting them.
- Resolve references to the pinned official meta-schema bundle without
  requiring callers or Bowtie registries to duplicate those resources.
- Replace quadratic `uniqueItems` scans for large arrays with canonical,
  collision-safe hash buckets while retaining direct small-array checks.
- Normalize RFC 3986 resource identity across scheme and host case, default
  ports, dot segments, and percent-encoded unreserved characters.
- Prevent `$anchor`, `$recursiveAnchor`, and `$dynamicAnchor` semantics from
  leaking into dialects where those keywords are not defined.
- Apply `MaxRegexBytes` to asserted `regex` format values before compiling
  attacker-controlled expressions.
- Restrict every built-in format name to the dialect that defines it while
  preserving explicit application-defined format extensions.
- Execute schema regular expressions with bounded ECMAScript and Unicode
  semantics, including lookaround and backreferences.
- Add executable examples, official-fixture-backed fuzz corpora, and separate
  compile, validation, reference, and adversarial scaling benchmarks.
- Scope built-in and custom vocabulary activation to each schema resource in
  compound documents, and reject unindexed reference sources without panic.
- Add local release gates and monorepo CI for per-dialect conformance,
  coverage, race, fuzz, mutation, analysis, API, docs, and releases.
- Emit deterministic keyword diagnostics with by-reference evaluation paths,
  condensed Detailed output, complete uncondensed Verbose hierarchies, and a
  dedicated retained-annotation API.

- Added exact JSON parsing, all six released dialects, complete pinned-suite
  discovery, references and dynamic scope, vocabulary processing, official
  meta-validation, standard formats and content policy, annotations, standard
  output, custom extensions, secure loaders, explicit limits, and Bowtie
  protocol support.
- Added pinned official fixture and meta-schema provenance plus a generated
  zero-skip, zero-failure manifest for 8,505 cases.
