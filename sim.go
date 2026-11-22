// Package echoimage says which build of the sim a binary runs, so the client's predictor can tell
// when it isn't the shard's.
package echoimage

import (
	"embed"

	predictplugin "echo_image/pkg/predict"
)

// source is what the sim is built from: the modules it requires, and the shard's and predictor's Go code
// and content, not the shard's tests and testdata. The shard's Docker build has no .git, so it can't
// stamp a commit instead.
//
//go:embed go.mod go.sum
//go:embed shards/game/main.go shards/game/shard/shard.go shards/game/shard/catalog.go
//go:embed shards/game/content shards/game/internal
//go:embed shards/game/predictor
//go:embed pkg/level/*.go pkg/levelstate/*.go pkg/queue/*.go
//go:embed pkg/history/*.go pkg/history/past/*.go pkg/interact/*.go pkg/netsync/*.go pkg/ref/*.go pkg/team/*.go
//go:embed pkg/input/*.go pkg/predict/*.go pkg/timestep/*.go
var source embed.FS

// SimVersion is the version (predictplugin.Version) of source with the build tags (rate60 picks 60 Hz): two
// builds with the same one run the same sim. The shard sends it in body_sync;
// client/scripts/predictor.mjs stamps it into predictor.wasm.
func SimVersion() string { return predictplugin.Version(source, predictplugin.BuildTags()) }
