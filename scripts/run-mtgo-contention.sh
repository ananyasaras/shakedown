#!/bin/sh
# usage: ./scripts/run-mtgo-contention.sh PAIRS SEED OUTDIR
set -eu
cd "$(dirname "$0")/.."
exec bin/shakedown -bin bin/mtgo.test -dir candidates/mtgo/telegram -pkg github.com/mtgo-labs/mtgo/telegram \
  -test TestReconnectManagerConcurrentStartStop -count 100 \
  -signature 'connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop' \
  -cpus none -pin 4 -hogs 8 -pairs "$1" -seed "$2" -out "$3"
