package history

import (
	"iter"

	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/history/past"
)

// Scene holds the tick's past.Scene, which a Builder makes before every judge. It is a derived resource:
// between ticks it keeps only memory to reuse, so the world may drop it whenever it likes.
type Scene struct {
	window past.Window
	scene  *past.Scene
}

// Invalidate drops the scene.
func (s *Scene) Invalidate() { s.scene = nil }

// Built reports whether there is a scene to drop.
func (s *Scene) Built() bool { return s.scene != nil }

// Past returns the tick's scene for a judge. It panics before a Builder built one this tick: a judge
// scheduled before the builder.
func (s *Scene) Past() *past.Scene {
	if s.scene == nil {
		panic("history: a judge read the Scene before a Builder built it; schedule the builder first")
	}

	return s.scene
}

// Builder builds this tick's Scene: each recorded thing as it is now, with its tags now, and its kept
// rows, and each client's view. A thing moves from its row a tick ago to now, as its owner's client draws
// it if it predicts it. A game's system holds one, after every system that adds a recorded thing and
// before every judge, and calls Build once a tick. Nothing between it and the judges may move a recorded
// thing.
type Builder struct {
	Scene     world.Res[*Scene]
	Histories world.Read[History]
	Things    Things
}

// Build builds tick's scene. views is each client's entity, and the view its screen showed as the tick
// began. O(T·W + T log T + P log P).
func (b Builder) Build(tick uint64, tags Tags, views iter.Seq2[world.Entity, float64]) {
	sc := b.Scene.Get()
	if sc.scene == nil {
		sc.scene = past.NewScene(sc.window)
	}

	scene := sc.scene
	scene.Reset(tick)

	var kept []past.Row

	for e, h := range b.Histories.All() {
		now, ok := b.Things.rowOf(e, tick)
		if !ok {
			continue
		}

		now.Tags = tags(e, tick)

		from := now.Center
		if prev, ok := h.At(tick - 1); ok {
			from = prev.Center
		}

		kept = h.AppendRows(kept[:0], tick)
		scene.Add(past.Thing{ID: uint64(e), Now: now, Predicted: h.Predicted, From: from, To: now.Center}, kept)
	}

	for e, view := range views {
		scene.AddClient(uint64(e), view)
	}

	scene.Build()
}
