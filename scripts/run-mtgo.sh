#!/bin/sh
# usage: ./scripts/run-mtgo.sh BINARY CPUS PERIOD PAIRS SEED OUTDIR
set -eu
cd "$(dirname "$0")/.."
exec bin/shakedown -bin "$1" -dir candidates/mtgo/telegram -pkg github.com/mtgo-labs/mtgo/telegram \
  -test TestReconnectManagerConcurrentStartStop -count 100 \
  -signature 'connection_lifecycle_test\.go:\d+: reconnect manager remained running after Stop' \
  -cpus "$2" -period "$3" -pairs "$4" -seed "$5" -out "$6"
