#!/usr/bin/env bash
set -euo pipefail

profile=$(mktemp)
trap 'rm -f "$profile"' EXIT
packages=$(go list ./...)
# The official suite exercises the ECMA engine and shared budgets through the
# public compiler. Count those calls even when the tests live in another package.
# shellcheck disable=SC2086
go test -coverpkg=./... -covermode=atomic -coverprofile="$profile" $packages
coverage=$(go tool cover -func="$profile" | awk '/^total:/ {gsub("%", "", $3); print $3}')
printf 'meaningful production statement coverage: %s%%\n' "$coverage"
if [[ "$coverage" != "100.0" ]]; then
	echo 'meaningful production coverage must be 100.0%' >&2
	exit 1
fi
