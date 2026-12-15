package history

import (
	"cmp"
	"iter"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/history/past"
	"echo_image/pkg/team"
)

// Things reads the recorded things: the tables a row is made of.
type Things struct {
	Transforms world.Read[physics2d.Transform2D]
	Bodies     world.Read[physics2d.PhysicsBody2D]
	Sides      team.Sides
}

// rowOf is thing e as it is at tick, living all of it: its first shape's kind and circle at its origin,
// and its side. Tags are the caller's: the record's are the next tick's, the scene's this tick's. It is
// false for an entity that is no recorded thing, or has no shape.
func (t Things) rowOf(e world.Entity, tick uint64) (past.Row, bool) {
	body, ok := t.Bodies.Get(e)
	pose, posed := t.Transforms.Get(e)
	if !ok || !posed || body.Shapes.Len() == 0 || !t.Sides.Teams.Has(e) || !t.Sides.Owners.Has(e) {
		return past.Row{}, false
	}

	shape := body.Shapes.At(0)

	return past.Row{
		Tick:   tick,
		Kind:   shape.CategoryBits,
		Side:   t.Sides.Of(e),
		Center: box2d.Vec2(pose.Position),
		Radius: shape.Radius,
		Until:  1,
	}, true
}

// endedThing is a thing that ended this tick, and the part of the tick it lived.
type endedThing struct {
	id    world.Entity
	until float64
}

// Recorder records this tick's row of every recorded thing, which is what this tick's syncs show of it.
// Judges meet it by its rows, at the view their client drew, and the game's sync sends them. It keeps those
// of every view Window allows (KeptRows), each written in place. A game's system holds one, after every
// writer of a recorded thing, and calls Record once a tick.
type Recorder struct {
	Window    past.Window
	Histories world.Write[History]
	Things    Things
}

// Record records tick's rows, each with tags of the next tick. ended is the things that ended this tick,
// each with the part of the tick it lived (0 to 1]; nil for none. O(T log D + D log D) for T things and D
// ended.
func (r Recorder) Record(tick uint64, tags Tags, ended iter.Seq2[world.Entity, float64]) {
	keep := int(r.Window.KeptRows()) //nolint:gosec // G115: a window is a few seconds of ticks.

	var gone []endedThing
	if ended != nil {
		for id, until := range ended {
			gone = append(gone, endedThing{id: id, until: until})
		}
	}

	slices.SortFunc(gone, func(a, b endedThing) int { return cmp.Compare(a.id, b.id) })

	for e, h := range r.Histories.All() {
		row, ok := r.Things.rowOf(e, tick)
		if !ok {
			continue
		}

		row.Tags = tags(e, tick+1)

		if i, ok := slices.BinarySearchFunc(gone, e, func(d endedThing, id world.Entity) int {
			return cmp.Compare(d.id, id)
		}); ok {
			row.Until = gone[i].until
		}

		r.Histories.Set(e, h.Record(row, keep))
	}
}
