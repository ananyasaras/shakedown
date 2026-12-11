#!/bin/sh
# Pre-registered mtgo experiments, strictly one trial at a time.
set -eu
cd "$(dirname "$0")/.."
./scripts/run-mtgo.sh bin/mtgo-forced.test 0.1 100ms 10 10 results/mtgo/positive-control
./scripts/run-mtgo.sh bin/mtgo.test 0.1 100ms 200 11 results/mtgo/primary-0.10
./scripts/run-mtgo.sh bin/mtgo.test 0.05 100ms 50 12 results/mtgo/secondary-0.05
./scripts/run-mtgo.sh bin/mtgo.test 0.1 10ms 50 12 results/mtgo/secondary-0.10-p10ms
