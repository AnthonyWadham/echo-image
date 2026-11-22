// Package history is lag compensation's server half: each recorded thing's rows (History), which
// RecordSystem writes once a tick, and the Scene of them that SceneSystem builds for the tick's judges.
// Its pure core, history/past, holds the row, the view rule, the window and the Scene, so judges and a
// client predictor import only that.
//
// A recorded thing has a History, a physics2d body whose first shape is its circle, a team.Team and a
// team.Owner, and a ref.Spawn. The game answers two questions through Game. A game whose things can
// end partway through a tick runs RecordSystem.Record from its own system, with what ended; sending
// rows to clients is the game's sync.
package history

import (
	"iter"

	"github.com/argus-labs/world-engine/pkg/cardinal"
)

// Game is what history asks the game each tick. Both funcs are required.
type Game struct {
	// Tags is e's tag bits at tick, as that tick's rules read them.
	Tags func(e cardinal.Entity, tick uint64) uint64
	// Views is each client's entity, and the view its screen showed as the tick began.
	Views func(w *cardinal.World, tick uint64) iter.Seq2[cardinal.Entity, float64]
}

// RegisterTypes registers History with the world.
func RegisterTypes(w *cardinal.World) {
	w.RegisterComponent[History]()
}
