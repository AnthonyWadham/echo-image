package past

import (
	"cmp"
	"math"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"

	"echo_image/pkg/interact"
)

// Sight is a thing as one target sync showed it: its entity and serial, and its row.
type Sight struct {
	Row

	ID     uint32
	Serial uint64
}

// Seen is a client predictor's copy of what the target syncs showed, kept as the server keeps each
// thing's History: each thing's rows by serial, as many ticks as the window keeps (KeptRows). Look
// builds from it the scene the client's own actions meet, as the server's judges build theirs. It is
// not safe for concurrent use.
type Seen struct {
	window Window
	things []seenThing // by serial
	synced []uint64    // the kept syncs' ticks: a ring, tick t at t % KeptRows, math.MaxUint64 for none
	newest uint64      // the newest tick seen
	scene  *Scene      // what Look returns
	kept   []Row       // scratch: one thing's kept rows
}

// seenThing is one thing's rows from the kept syncs: a ring, tick t's at t % KeptRows. A slot of
// another tick holds none of it.
type seenThing struct {
	id     uint32
	serial uint64
	last   uint64 // the newest tick a sync showed it
	rows   ring
}

// ring is a Ring over a slice.
type ring []Row

func (r ring) Len() int     { return len(r) }
func (r ring) At(i int) Row { return r[i] }

// NewSeen returns a Seen that keeps the rows w keeps, with nothing seen.
func NewSeen(w Window) *Seen {
	s := &Seen{window: w, scene: NewScene(w), synced: make([]uint64, w.KeptRows())}
	s.Forget()

	return s
}

// See keeps what the target sync of tick showed, so an action can meet each thing across the views it
// is drawn over: each one's row by serial, as many ticks as the server keeps rows (Window.KeptRows). A
// sync older than those is dropped. The newest sync says which things are still there: those that lived
// its whole tick, since the server removes one that ended at the end of its tick, before any later
// frame acts. O(T log T) for T things, with no allocations but a new thing's ring.
func (s *Seen) See(tick uint64, sights []Sight) {
	keep := uint64(len(s.synced))
	if tick+keep <= s.newest {
		return
	}

	s.newest, s.synced[tick%keep] = max(s.newest, tick), tick
	for _, sight := range sights {
		sight.Tick = tick

		i, ok := slices.BinarySearchFunc(s.things, sight.Serial, func(t seenThing, serial uint64) int {
			return cmp.Compare(t.serial, serial)
		})
		if !ok { // sized at its first row: every other slot holds it, at a tick not its own
			rows := slices.Repeat(ring{sight.Row}, len(s.synced))
			s.things = slices.Insert(s.things, i, seenThing{id: sight.ID, serial: sight.Serial, rows: rows})
		}

		t := &s.things[i]
		t.rows[tick%keep], t.last = sight.Row, max(t.last, tick)
	}

	s.things = slices.DeleteFunc(s.things, func(t seenThing) bool { return t.last+keep <= s.newest })
}

// Forget drops every sync it saw: after a reconnect or a server restart.
func (s *Seen) Forget() {
	s.things, s.newest = s.things[:0], 0
	for i := range s.synced {
		s.synced[i] = math.MaxUint64
	}
}

// Look is the actor a client's action at view acts as on tick, its view held as the server holds it
// (Window.Clamp), and the scene it meets, as the server's judges build it: each thing still there, by its
// kept rows. A thing predicted names moves from where the client predicted it a tick before to where it
// predicts it now. No scene when a target sync of the view's ticks isn't here: then the action meets no
// thing, and the client can't trust what it did. The scene is reused by the next Look.
func (s *Seen) Look(side interact.Side, view float64, tick uint64,
	predicted func(id uint32, serial uint64) (from, to box2d.Vec2, ok bool),
) (Actor, *Scene) {
	a := Actor{Side: side, View: s.window.Clamp(view, tick), Predicted: true}

	keep := uint64(len(s.synced))
	for t := uint64(math.Floor(a.View)); t <= uint64(math.Ceil(a.View))+1; t++ {
		if s.synced[t%keep] != t {
			return a, nil
		}
	}

	s.scene.Reset(tick)

	for i := range s.things {
		t := &s.things[i]

		now, ok := RowAt(t.rows, s.newest)
		if !ok || now.Until < 1 {
			continue
		}

		th := Thing{ID: t.id, Serial: t.serial, Now: now, From: now.Center, To: now.Center}
		if from, to, moved := predicted(t.id, t.serial); moved {
			th.Predicted, th.From, th.To = true, from, to
		}

		s.kept = AppendKept(s.kept[:0], t.rows, s.newest)
		s.scene.Add(th, s.kept)
	}

	s.scene.Build()

	return a, s.scene
}
