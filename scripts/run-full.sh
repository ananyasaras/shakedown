#!/bin/sh
# The pre-registered full experiment. Runs strictly one trial at a time.
set -eu
cd "$(dirname "$0")/.."
./scripts/run-delinoio.sh 0.1 200 2 results/full-primary-0.10
bin/shakedown -bin bin/sandrun-fixed.test -dir candidates/delinoio-mono-fixed/go/sandrun \
  -pkg github.com/delinoio/mono/go/sandrun -test TestTransferWriteResumeAndNextChunkBudget \
  -signature "$(cat scripts/signatures/delinoio.txt)" -cpus 0.1 -pairs 200 -seed 2 -out results/full-control-fixed-0.10
for q in 0.05 0.15 0.25 0.5; do
  ./scripts/run-delinoio.sh $q 50 3 results/dose-$q
done
