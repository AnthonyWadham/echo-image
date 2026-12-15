package levelstate_test

import (
	"crypto/sha256"
	"strings"
	"testing"

	"github.com/argus-labs/world-engine/world/worldtest"

	"echo_image/pkg/levelstate"
)

// Init makes the default map live at epoch 1, and the first tick keeps it.
func TestInitMakesTheDefaultLive(t *testing.T) {
	cfg := config(t)
	w, sc := newWorld(t, maps(t, cfg))
	want := levelstate.Current{ID: "open", Hash: sha256.Sum256(cfg.Maps["open"]), Epoch: 1}
	if got := state(w); got != want {
		t.Errorf("state %+v after Init, want %+v", got, want)
	}
	w.Tick()
	if got := state(w); got != want || sc.shapes[w.TickNum()] != 4 {
		t.Errorf("the first tick: state %+v and %d shapes seen, want %+v and open's 4", got, sc.shapes[w.TickNum()], want)
	}
}

// A restore replaces state after Init. The first system of the next tick reads the map state names, and
// raises the epoch only if the live map changed: a file that differs in this build, a change requested
// before the snapshot, or a snapshot from before levelstate (no map).
func TestRestore(t *testing.T) {
	cfg := config(t)
	open, pillar := sha256.Sum256(cfg.Maps["open"]), sha256.Sum256(cfg.Maps["pillar"])
	for _, c := range []struct {
		name     string
		restored levelstate.Current
		want     levelstate.Current
		shapes   int
	}{
		{
			"another map", levelstate.Current{ID: "pillar", Hash: pillar, Epoch: 5},
			levelstate.Current{ID: "pillar", Hash: pillar, Epoch: 5}, 5,
		},
		{
			"a map whose file changed", levelstate.Current{ID: "pillar", Hash: sha256.Sum256(nil), Epoch: 5},
			levelstate.Current{ID: "pillar", Hash: pillar, Epoch: 6}, 5,
		},
		{
			"a change requested", levelstate.Current{ID: "open", Hash: open, Epoch: 5, Next: "pillar"},
			levelstate.Current{ID: "pillar", Hash: pillar, Epoch: 6}, 5,
		},
		{
			"no map", levelstate.Current{},
			levelstate.Current{ID: "open", Hash: open, Epoch: 1}, 4,
		},
	} {
		w, sc := newWorld(t, maps(t, cfg))
		worldtest.SetSingleton(w, c.restored)
		w.Tick()
		if got := state(w); got != c.want || sc.shapes[w.TickNum()] != c.shapes {
			t.Errorf("%s: state %+v and %d shapes seen, want %+v and %d", c.name, got, sc.shapes[w.TickNum()], c.want,
				c.shapes)
		}
	}
}

// A restored map the build lacks stops the tick: only a world purge clears it.
func TestRestoreOfAMapTheBuildLacksStops(t *testing.T) {
	w, _ := newWorld(t, maps(t, config(t)))
	worldtest.SetSingleton(w, levelstate.Current{ID: "cave", Epoch: 3})
	_, err := w.TickErr()
	if want := `map "cave" isn't in this build; run world purge`; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want an error with %q", err, want)
	}
}
