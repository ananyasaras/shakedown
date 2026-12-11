#!/bin/sh
# Rebuilds the *.log fixtures from real test runs. Absolute paths are replaced
# so the fixtures do not depend on where they were made.
set -eu
cd "$(dirname "$0")"
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
go test -race -c -o "$bin/kinds.test" .
goroot=$(go env GOROOT)
for t in Assert Panic PanicOtherGoroutine PanicInSubtest FatalError Exit Hang Race SubFail Pass; do
	"$bin/kinds.test" -test.run="^Test$t\$" -test.v=test2json -test.timeout=1s >"$t.log" 2>&1 || true
	sed -i "s|$PWD|/src/kinds|g; s|$goroot|/goroot|g" "$t.log"
done
