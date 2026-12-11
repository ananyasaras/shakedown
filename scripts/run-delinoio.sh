#!/bin/sh
# usage: ./scripts/run-delinoio.sh CPUS PAIRS SEED OUTDIR
set -eu
cd "$(dirname "$0")/.."
exec bin/shakedown -bin bin/sandrun.test -dir candidates/delinoio-mono/go/sandrun \
  -pkg github.com/delinoio/mono/go/sandrun -test TestTransferWriteResumeAndNextChunkBudget \
  -signature "$(cat scripts/signatures/delinoio.txt)" -cpus "$1" -pairs "$2" -seed "$3" -out "$4"
