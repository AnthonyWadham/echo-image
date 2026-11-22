package history

import (
	"cmp"
	"iter"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/pkg/cardinal"
	"github.com/argus-labs/world-engine/pkg/plugin/physics2d"

	"echo_image/pkg/history/past"
	"echo_image/pkg/team"
)

// recordRow is a thing that keeps its history.
type recordRow struct {
	History   History
	Transform physics2d.Transform2D
	Body      physics2d.PhysicsBody2D
	Team      team.Team
	Owner     team.Owner
}

// endedThing is a thing that ended this tick, and the part of the tick it lived.
type endedThing struct {
	id    cardinal.EntityID
	until float64
}

// RecordSystem (PostUpdate, first, so after every writer) records this tick's row of every
// recorded thing, which is what this tick's syncs show of it. Judges meet it by its rows, at the view
// their client drew, and the game's sync sends them. It keeps those of every view the window allows
// (KeptRows), each written in place: O(T log D + D log D) for T things and D ended.
//
// Run records with nothing ended partway through the tick. A game where things can runs Record from
// its own system instead, which reads what ended.
type RecordSystem struct {
	Window past.Window
	Game   Game
	ended  []endedThing // scratch: this tick's ended things, by ID
}

// Run records this tick's rows, every thing living all of the tick.
func (s *RecordSystem) Run(w *cardinal.World) { s.Record(w, nil) }

// Record records this tick's rows. ended is the things that ended this tick, each with the part of the
// tick it lived (0 to 1]; nil for none.
func (s *RecordSystem) Record(w *cardinal.World, ended iter.Seq2[cardinal.EntityID, float64]) {
	keep := int(s.Window.KeptRows()) //nolint:gosec // G115: a window is a few seconds of ticks.
	tick := w.TickHeight()

	s.ended = s.ended[:0]
	if ended != nil {
		for id, until := range ended {
			s.ended = append(s.ended, endedThing{id: id, until: until})
		}
	}

	slices.SortFunc(s.ended, func(a, b endedThing) int { return cmp.Compare(a.id, b.id) })

	for e := range w.Contains[recordRow]().Iter() {
		if e.Get[physics2d.PhysicsBody2D]().Shapes.Len() == 0 {
			continue
		}

		row := rowOf(e, tick)
		row.Tags = s.Game.Tags(e, tick+1)

		if i, ok := slices.BinarySearchFunc(s.ended, e.ID(), func(d endedThing, id cardinal.EntityID) int {
			return cmp.Compare(d.id, id)
		}); ok {
			row.Until = s.ended[i].until
		}

		e.Set(e.Get[History]().Record(row, keep))
	}
}

// rowOf is thing e as it is at tick, living all of it: its first shape's kind and circle at its origin,
// and its side. Tags are the caller's: the record's are the next tick's, the scene's this tick's.
func rowOf(e cardinal.Entity, tick uint64) past.Row {
	shape := e.Get[physics2d.PhysicsBody2D]().Shapes.At(0)

	return past.Row{
		Tick:   tick,
		Kind:   shape.CategoryBits,
		Side:   team.SideOf(e),
		Center: box2d.Vec2(e.Get[physics2d.Transform2D]().Position),
		Radius: shape.Radius,
		Until:  1,
	}
}
