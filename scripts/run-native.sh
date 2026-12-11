#!/bin/sh
# The native Ubuntu replication (plan in docs/study-plans.md): three published
# experiments with new seeds, into results/native-ubuntu/. An existing result
# directory is never reused: shakedown refuses it and this script stops.
# Needs: GOTOOLCHAIN=go1.27.5 ./scripts/setup-candidates.sh delinoio sample
set -eu
cd "$(dirname "$0")/.."
out=results/native-ubuntu
for d in delinoio-0.10 delinoio-fixed-0.10 compare/natssrv-q10 compare/natssrv-hogs8; do
	if [ -e "$out/$d" ]; then
		echo "$out/$d already exists; move it aside or choose new names" >&2
		exit 1
	fi
done
echo "== A: delinoio original"
./scripts/run-delinoio.sh 0.1 200 81 "$out/delinoio-0.10"
echo "== B: delinoio fixed"
bin/shakedown -bin bin/sandrun-fixed.test -dir candidates/delinoio-mono-fixed/go/sandrun \
	-pkg github.com/delinoio/mono/go/sandrun -test TestTransferWriteResumeAndNextChunkBudget \
	-signature "$(cat scripts/signatures/delinoio.txt)" -cpus 0.1 -pairs 200 -seed 82 -out "$out/delinoio-fixed-0.10"
echo "== C: nats-server before/after"
./scripts/run-compare.sh 83 "$out/compare"
