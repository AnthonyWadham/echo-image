#!/usr/bin/env bash
# Every check this repo has, at both tick rates; CI runs it (.github/workflows/check.yml). `scripts/check.sh
# go` runs the Go half, which needs only Go; the client half needs bun too. The pre-push hook runs it all:
# git config core.hooksPath .githooks
set -euo pipefail
cd "$(dirname "$0")/.."

# The client's World SDK is packed from the world-engine go.mod pins (client/scripts/world-sdk.mjs).
we=$(go list -m -f '{{.Version}}' github.com/argus-labs/world-engine)
if ! grep -qF "\"@argus-labs/world\": \"file:./sdk/argus-labs-world-$we.tgz\"" client/package.json; then
	echo "client: the World SDK isn't world-engine $we's. Run moon run client:world-sdk." >&2
	exit 1
fi

unformatted=$(gofmt -l ./*.go shards pkg scripts)
if [ -n "$unformatted" ]; then
	echo "gofmt: not formatted: $unformatted" >&2
	exit 1
fi
go tool world gen --check # world.lock, the generated codecs and the .proto match the source
go tool world vet --enforce # World's determinism rules
for tags in "" rate60; do
	go vet -tags "$tags" ./...
	GOOS=js GOARCH=wasm go vet -tags "$tags" ./shards/game/predictor
	go test -tags "$tags" ./...
done
if [ "${1:-}" = go ]; then
	exit 0
fi
cd client
bun run typecheck
GOFLAGS=-tags=rate60 bun run test
bun run test # last, so the predictor.wasm left behind is the default 20 Hz build
