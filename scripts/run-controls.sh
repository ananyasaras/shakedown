#!/bin/sh
# Original and upstream-fixed versions of the two reproduced sample flakes, under
# the sample's three conditions with a new seed (plan in docs/study-plans.md).
# Needs: ./scripts/setup-candidates.sh sample
cd "$(dirname "$0")/.."
run() {
	name=$1 repo=$2 pkg=$3 test=$4
	for cond in "q100 -cpus 0.1 -period 100ms" "q10 -cpus 0.1 -period 10ms" "hogs8 -pin 4 -hogs 8"; do
		set -- $cond
		label=$1
		shift
		for version in original fixed; do
			case $version in
			original) bin=$name src=$repo ;;
			fixed) bin=$name-fixed src=$repo-fixed ;;
			esac
			out=results/controls/$name-$label-$version
			[ -e "$out" ] && continue # never overwrite; finished cases are kept
			echo "== $name $label $version"
			bin/shakedown -bin "bin/sample/$bin.test" -dir "candidates/sample/$src/$pkg" -test "$test" \
				-signature '(?s).' "$@" -pairs 100 -seed 61 -out "$out" || echo "FAILED $name $label $version"
		done
	done
}
run natsgo nats.go jetstream/test TestKeyValueWithSources
run natssrv nats-server server TestMQTTRetainedMessageWithDelSubjectIsNotRestored
