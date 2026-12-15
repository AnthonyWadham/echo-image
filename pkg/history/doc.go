// Package history is lag compensation's server half: each recorded thing's rows (History), which a
// Recorder writes once a tick, and the Scene of them that a Builder makes for the tick's judges. Its pure
// core, history/past, holds the row, the view rule, the window, the Scene and a client predictor's copy of
// the rows (Seen), so judges and a client predictor import only that.
//
// A recorded thing has a History, a physics2d body whose first shape is its circle, a team.Team and a
// team.Owner. The plugin has no systems: a game's systems hold its handle bundles and answer what only
// the game knows. Recorder.Record takes the tags of each thing and what ended partway through the tick,
// Builder.Build the tags and each client's view, and Targets.Sync the viewers, whom it sends the rows
// as TargetSync.
package history

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/history/past"
)

// Module declares History, the TargetSync event and the Scene, whose clients' views window holds.
func Module(window past.Window) world.ModuleDef {
	return world.Module("history",
		world.Component[History](),
		world.Event[TargetSync](world.To(func(s TargetSync) world.Identity { return s.To })),
		world.Resource(func() *Scene { return &Scene{window: window} }),
	)
}

// Tags is a game's tag bits of e at tick, as that tick's rules read them.
type Tags func(e world.Entity, tick uint64) uint64
