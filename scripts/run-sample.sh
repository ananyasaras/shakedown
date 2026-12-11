#!/bin/sh
# Rule-based sample: the same three conditions for every sampled case (rule in docs/study-plans.md).
# Needs candidates/sample/ at the parent revisions and bin/sample/*.test.
cd "$(dirname "$0")/.."
mkdir -p results/sample
run() {
	name=$1 dir=$2 test=$3
	for cond in "q100 -cpus 0.1 -period 100ms" "q10 -cpus 0.1 -period 10ms" "hogs8 -pin 4 -hogs 8"; do
		set -- $cond
		label=$1
		shift
		out=results/sample/$name-$label
		[ -e "$out" ] && continue # never overwrite; finished cases are kept
		echo "== $name $label"
		bin/shakedown -bin "bin/sample/$name.test" -dir "candidates/sample/$dir" -test "$test" \
			-signature '(?s).' "$@" -pairs 100 -seed 51 -out "$out" || echo "FAILED $name $label"
	done
}
run raft raft TestRaft_LeadershipTransferLeaderRejectsClientRequests
run quic quic-go/internal/utils TestRandomNumbers
run natsgo nats.go/jetstream/test TestKeyValueWithSources
run grpc grpc-go/balancer/autosharding Test/AggregatedConnectivityStateAndAutoConnect
run natssrv nats-server/server TestMQTTRetainedMessageWithDelSubjectIsNotRestored
