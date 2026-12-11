#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
exec bin/shakedown -bin bin/crewship.test -dir candidates/crewship/internal/pipeline \
  -pkg github.com/crewship-ai/crewship/internal/pipeline \
  -test TestResume_DefinitionEditedWhileWaitingForSlot_Interrupted \
  -signature "$(cat scripts/signatures/crewship.txt)" -cpus 0.5 -period 100ms -pairs 500 -seed 43 \
  -out results/crewship/confirm-0.5
