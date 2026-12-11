#!/bin/sh
# nats-server before and after its upstream fix, interleaved (plan in docs/study-plans.md).
# usage: ./scripts/run-compare.sh [SEED OUTPREFIX]   (default: 71 results/compare, the published run)
# Needs: ./scripts/setup-candidates.sh sample
cd "$(dirname "$0")/.."
seed=${1:-71}
prefix=${2:-results/compare}
for cond in "q10 -cpus 0.1 -period 10ms" "hogs8 -pin 4 -hogs 8"; do
	set -- $cond
	label=$1
	shift
	out=$prefix/natssrv-$label
	if [ -e "$out" ]; then # never overwrite
		echo "== $label: $out exists, not run again"
		continue
	fi
	echo "== $label"
	bin/shakedown -bin bin/sample/natssrv.test -dir candidates/sample/nats-server/server \
		-after-bin bin/sample/natssrv-fixed.test -after-dir candidates/sample/nats-server-fixed/server \
		-test TestMQTTRetainedMessageWithDelSubjectIsNotRestored \
		-signature '(?s).' "$@" -pairs 100 -seed "$seed" -out "$out" || echo "FAILED $label"
done
