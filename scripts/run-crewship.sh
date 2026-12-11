#!/bin/sh
# Exploratory screening of crewship candidate 001, one trial at a time.
set -eu
cd "$(dirname "$0")/.."
run() {
  bin/shakedown -bin bin/crewship.test -dir candidates/crewship/internal/pipeline \
    -pkg github.com/crewship-ai/crewship/internal/pipeline \
    -test TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted \
    -signature "$(cat scripts/signatures/crewship.txt)" "$@"
}
run -cpus 0.05,0.1,0.25,0.5 -period 100ms -pairs 20 -seed 41 -out results/crewship/sweep-p100ms
run -cpus 0.1,0.25,0.5 -period 10ms -pairs 20 -seed 41 -out results/crewship/sweep-p10ms
run -pin 4 -hogs 8 -pairs 100 -seed 42 -out results/crewship/contention-hogs8
run -pin 4 -hogs 32 -pairs 100 -seed 42 -out results/crewship/contention-hogs32
