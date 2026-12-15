package past_test

import (
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"

	"echo_image/pkg/history/past"
	"echo_image/pkg/interact"
)

// A client's action meets what its syncs showed as the server's judges meet it: each thing the newest
// sync showed for its whole tick, by serial, where its view drew it, and its own predicted things where
// it predicts them. A sync older than the rows it keeps changes nothing, and with a sync of its view
// missing it meets no thing.
func TestSeenLooksAsTheServerJudges(t *testing.T) {
	keep := sceneWindow.KeptRows()
	me := interact.Side{Owner: 1, Team: 1}

	enemy := past.Sight{
		ID: 7, Serial: 70,
		Kind: ghost, Side: interact.Side{Owner: 9, Team: 2}, Center: box2d.Vec2{X: 5}, Radius: 0.5, Until: 1,
	}
	ending := enemy
	ending.ID, ending.Serial, ending.Center = 8, 80, box2d.Vec2{X: -5}
	mine := enemy
	mine.ID, mine.Serial, mine.Side, mine.Center = 1, 10, me, box2d.Vec2{Y: 5}
	before := enemy // another thing, which held the enemy's ID until the view's ticks
	before.Serial, before.Center = 60, box2d.Vec2{X: 20}

	seen := past.NewSeen(sceneWindow)
	now := 3 * keep

	for tick := now - keep + 1; tick <= now; tick++ {
		if tick == now {
			ending.Until = 0.5
		}

		first := enemy
		if tick < now-2 { // Clamp holds the view at now-2
			first = before
		}

		seen.See(tick, []past.Sight{first, ending, mine})
	}

	// As old as the kept rows allow, and no older: it would take the ring slot of a sync the view needs.
	seen.See(now-1-keep, []past.Sight{enemy})

	predicted := func(_ uint64, serial uint64) (box2d.Vec2, box2d.Vec2, bool) {
		if serial == mine.Serial {
			return box2d.Vec2{Y: -5}, box2d.Vec2{Y: -5}, true
		}

		return box2d.Vec2{}, box2d.Vec2{}, false
	}

	a, scene := seen.Look(me, float64(now-1), now, predicted)
	if scene == nil {
		t.Fatal("no scene with every sync of the view here")
	}

	for _, c := range []struct {
		name string
		at   box2d.Vec2
		want uint64 // its serial, 0 for no thing
	}{
		{"another player's thing", box2d.Vec2{X: 5}, 70},
		{"a thing that ended in the newest tick", box2d.Vec2{X: -5}, 0},
		{"my own thing, where I predict it", box2d.Vec2{Y: -5}, 10},
		{"my own thing, where its rows are", box2d.Vec2{Y: 5}, 0},
	} {
		got := scene.Cast(a, circle(c.at), meetAll, nil)
		if c.want == 0 && len(got) != 0 || c.want != 0 && (len(got) != 1 || got[0].Serial != c.want) {
			t.Errorf("%s: met %+v, want serial %d", c.name, got, c.want)
		}
	}

	seen.Forget()
	seen.See(now, []past.Sight{enemy})

	if _, scene = seen.Look(me, float64(now-1), now, predicted); scene != nil {
		t.Fatal("a scene with the syncs of the view's ticks forgotten")
	}
}

// Look needs the sync of each tick its view draws from, back to the oldest view Clamp allows: with one
// missing, the action meets no thing.
func TestSeenNeedsEachSyncOfTheView(t *testing.T) {
	tick := 3 * sceneWindow.KeptRows()
	oldest := tick - sceneWindow.Ticks() // where Clamp holds a view of 0

	for _, c := range []struct {
		name    string
		missing uint64 // 0 for none
		want    bool
	}{
		{"every sync here", 0, true},
		{"the view's own tick missing", oldest, false},
		{"the tick after it missing", oldest + 1, false},
	} {
		seen := past.NewSeen(sceneWindow)

		for s := oldest; s < tick; s++ {
			if s != c.missing {
				seen.See(s, nil)
			}
		}

		if _, scene := seen.Look(interact.Side{}, 0, tick, nil); (scene != nil) != c.want {
			t.Errorf("%s: a scene is %v, want %v", c.name, scene != nil, c.want)
		}
	}
}
