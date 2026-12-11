#!/bin/sh
# Fetches the third-party projects at the exact revisions studied and builds
# the binaries the run-*.sh scripts expect. Needs network access.
#
# usage: ./scripts/setup-candidates.sh [delinoio] [mtgo] [crewship] [sample]   (default: all)
#
# This builds other people's code. Running the experiments runs their tests.
set -eu
cd "$(dirname "$0")/.."
root=$PWD
mkdir -p candidates bin

# at DIR REV: fail unless DIR is checked out at exactly REV.
at() {
	got=$(git -C "$1" rev-parse HEAD)
	if [ "$got" != "$2" ]; then
		echo "$1 is at $got, want $2. Move it aside and rerun." >&2
		exit 1
	fi
}

# fetch DIR URL REV [SPARSE_PATH...]
fetch() {
	dir=$1 url=$2 rev=$3
	shift 3
	if [ ! -d "$dir" ]; then
		git clone --quiet --filter=blob:none --no-checkout "$url" "$dir"
		[ $# -eq 0 ] || git -C "$dir" sparse-checkout set "$@"
		git -C "$dir" checkout --quiet --detach "$rev"
	fi
	at "$dir" "$rev"
}

# worktree BASE DIR REV: a second checkout sharing BASE's objects.
worktree() {
	[ -d "$2" ] || git -C "$1" worktree add --quiet --detach "$root/$2" "$3"
	at "$2" "$3"
}

# build DIR PACKAGE NAME [go test flags...]
build() {
	dir=$1 pkg=$2 name=$3
	shift 3
	echo "building bin/$name"
	go test -C "$dir" "$@" -c -o "$root/bin/$name" "$pkg"
}

delinoio() {
	fetch candidates/delinoio-mono https://github.com/delinoio/mono \
		64431b7163b5768671ade32acd8d65dd47adf555 go/sandrun go/uuidv7 protos/delino/sandrun
	# The upstream fix: the negative control.
	worktree candidates/delinoio-mono candidates/delinoio-mono-fixed \
		94cb667ddcf10fbd4e1afbf828ee63537f5e76c0
	build candidates/delinoio-mono ./go/sandrun sandrun.test
	build candidates/delinoio-mono-fixed ./go/sandrun sandrun-fixed.test
}

mtgo() {
	rev=a13a49ca0fdd3d5d4b2ad0102784f7597fa86ba5
	fetch candidates/mtgo https://github.com/mtgo-labs/mtgo "$rev"
	# Positive control: sleep before the second Start so that Stop always wins.
	worktree candidates/mtgo candidates/mtgo-forced "$rev"
	file=candidates/mtgo-forced/telegram/connection_lifecycle_test.go
	if ! grep -q 'FORCED:' "$file"; then
		awk '
			/^func TestReconnectManagerConcurrentStartStop\(/ { inside = 1 }
			inside && prev ~ /}\(\)$/ && /rm\.Start\(t\.Context\(\)\)/ {
				print "\t\ttime.Sleep(time.Millisecond) // FORCED: let Stop win (positive control only)"
				inside = 0
			}
			{ print; prev = $0 }
		' "$file" >"$file.new"
		mv "$file.new" "$file"
	fi
	if [ "$(grep -c 'FORCED:' "$file")" != 1 ]; then
		echo "could not apply the positive-control edit to $file" >&2
		exit 1
	fi
	build candidates/mtgo ./telegram mtgo.test
	build candidates/mtgo-forced ./telegram mtgo-forced.test
}

crewship() {
	fetch candidates/crewship https://github.com/crewship-ai/crewship \
		0eed02d1994aa3ef1dc23c04edd022738cec80fb
	# The CI job that failed runs with the race detector (needs a C compiler).
	build candidates/crewship ./internal/pipeline crewship.test -race
}

# The rule-based sample: parents of one flaky-test fix per repository (rule in docs/study-plans.md).
sample() {
	mkdir -p candidates/sample bin/sample
	s=candidates/sample
	fetch $s/raft https://github.com/hashicorp/raft 62cc4fcec12301fa984efe0cafdc4328e70906b5
	fetch $s/quic-go https://github.com/quic-go/quic-go 75a14060a642933891adbf1100b056a3392da7e7
	fetch $s/nats.go https://github.com/nats-io/nats.go a460b81aa6ccb73294a99b4655a0ec32bdb23878
	fetch $s/grpc-go https://github.com/grpc/grpc-go d619b5d0208981a4c74c418fe03f486ad6595862
	fetch $s/nats-server https://github.com/nats-io/nats-server 7b9df4a6d176ff2f3d8518aa7de18070e8e2d375
	# The upstream fixes of the two reproduced flakes, as controls (test code only).
	worktree $s/nats.go $s/nats.go-fixed 31953ef9f98a5a45e0cb0829ab3acb8a0baebede
	worktree $s/nats-server $s/nats-server-fixed 55261e8793c6de7f80e4adf497dd3bdd34d6998f
	build $s/nats.go-fixed ./jetstream/test sample/natsgo-fixed.test -modfile=go_test.mod
	build $s/nats-server-fixed ./server sample/natssrv-fixed.test
	build $s/raft . sample/raft.test
	build $s/quic-go ./internal/utils sample/quic.test
	build $s/nats.go ./jetstream/test sample/natsgo.test -modfile=go_test.mod
	build $s/grpc-go ./balancer/autosharding sample/grpc.test
	build $s/nats-server ./server sample/natssrv.test
}

[ $# -gt 0 ] || set -- delinoio mtgo crewship sample
for target; do
	case $target in
	delinoio | mtgo | crewship | sample) "$target" ;;
	*)
		echo "unknown target: $target" >&2
		exit 2
		;;
	esac
done
echo "building bin/shakedown"
go build -o bin/shakedown ./cmd/shakedown
echo done
