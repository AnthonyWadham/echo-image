// Package history is lag compensation's server half: each recorded thing's rows (History), which
// RecordSystem writes once a tick, and the Scene of them that SceneSystem builds for the tick's judges.
// Its pure core, history/past, holds the row, the view rule, the window, the Scene and a client
// predictor's copy of the rows (Seen), so judges and a client predictor import only that.
//
// A recorded thing has a History, a physics2d body whose first shape is its circle, a team.Team and a
// team.Owner, and a ref.Spawn. The game answers three questions through Game. A game whose things can
// end partway through a tick runs RecordSystem.Record from its own system, with what ended. SyncSystem
// sends each viewer the rows as target_sync.
package history

import (
	"iter"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/netsync"
)

// Game is what history asks the game each tick. Every func is required.
type Game struct {
	// Tags is e's tag bits at tick, as that tick's rules read them.
	Tags func(e cardinal.Entity, tick uint64) uint64
	// Views is each client's entity, and the view its screen showed as the tick began.
	Views func(w *cardinal.World, tick uint64) iter.Seq2[cardinal.Entity, float64]
	// Viewers is who is sent target_sync this tick.
	Viewers func(w *cardinal.World) []netsync.Viewer
}

// RegisterTypes registers History and the target_sync event with the world.
func RegisterTypes(w *cardinal.World) {
	w.RegisterComponent[History]()
	w.RegisterEvent[TargetSync]()
}
