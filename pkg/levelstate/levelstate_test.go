package levelstate_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	"github.com/argus-labs/world-engine/world/worldtest"

	"echo_image/pkg/level"
	"echo_image/pkg/levelstate"
)

type spawn struct {
	Team int `json:"team"`
}

var schema = level.Schema{
	Kinds: level.Kinds{"wall": {CategoryBits: 1, MaskBits: math.MaxUint64}},
	Types: level.Types{"spawn": reflect.TypeFor[spawn]()},
}

func pt(x, y float64) level.Point { return level.Point{int32(x * level.Unit), int32(y * level.Unit)} }

// file returns a map's file: a 20 x 12 m edge of 4 segments, a spawn, and solids.
func file(t *testing.T, solids ...level.Solid) []byte {
	t.Helper()
	edge := []level.Point{pt(-10, -6), pt(-10, 6), pt(10, 6), pt(10, -6)}
	data, err := level.Encode(level.Map{
		Solids:  solids,
		Edges:   []level.Loop{{Src: 1, Kind: "wall", Points: edge}},
		Objects: []level.Object{{ID: 2, Type: "spawn", At: pt(-8, 0), Props: spawn{Team: 1}}},
	}, schema)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// config has two maps: open, the default, is the edge alone (4 shapes), and pillar adds one (5).
func config(t *testing.T) levelstate.Config {
	t.Helper()
	pillar := level.Solid{Src: 3, Kind: "wall", Circle: &level.Circle{Center: pt(0, 0), Radius: level.Unit}}
	return levelstate.Config{
		Maps:    map[string][]byte{"open": file(t), "pillar": file(t, pillar)},
		Schema:  schema,
		Default: "open",
	}
}

// script is what a test's game does and sees, by tick: a script by tick number gives the harness's
// second world the same asks.
type script struct {
	asks   map[world.TickNum]string
	errs   map[world.TickNum]error
	shapes map[world.TickNum]int
}

// asker asks for the map its script names for this tick, after levelstate's system, as a game's system
// would.
type asker struct {
	Script  *script
	Maps    *levelstate.Maps
	Current world.WriteSingleton[levelstate.Current]
}

func (s asker) Run(t world.Tick) {
	if id, ok := s.Script.asks[t.Number]; ok {
		s.Script.errs[t.Number] = s.Maps.Change(s.Current, id)
	}
}

// probe keeps how many shapes the live map has, as a system after the asker sees it.
type probe struct {
	Script *script
	Live   levelstate.Live
}

func (s probe) Run(t world.Tick) { s.Script.shapes[t.Number] = s.Live.Engine().Counters().ShapeCount }

// newWorld runs levelstate's module first, then a game of an asker and a probe, and runs Init.
func newWorld(t *testing.T, m *levelstate.Maps) (*worldtest.Harness, *script) {
	t.Helper()
	sc := &script{asks: map[world.TickNum]string{}, errs: map[world.TickNum]error{}, shapes: map[world.TickNum]int{}}
	const stage world.StageName = "tick"
	w := worldtest.NewWithOptions(t, world.Options{Stages: []world.StageName{stage}},
		levelstate.Module(m, stage),
		world.Module("game", world.Stage(stage,
			world.System(asker{Script: sc, Maps: m}),
			world.System(probe{Script: sc, Live: levelstate.Live{Maps: m}}),
		)),
	)
	return w, sc
}

// maps builds cfg's maps.
func maps(t *testing.T, cfg levelstate.Config) *levelstate.Maps {
	t.Helper()
	m, err := levelstate.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func state(w *worldtest.Harness) levelstate.Current {
	return worldtest.GetSingleton[levelstate.Current](w)
}

// New refuses a map with no ID, a map that doesn't decode, one the game's rules refuse, and a default
// that isn't a map.
func TestNewRefuses(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*levelstate.Config)
		want string
	}{
		{"a map with no ID", func(c *levelstate.Config) { c.Maps[""] = c.Maps["open"] }, "a map has no ID"},
		{"a map that doesn't decode", func(c *levelstate.Config) { c.Maps["broken"] = []byte("{}") }, "map broken: "},
		{"a default that isn't a map", func(c *levelstate.Config) { c.Default = "cave" }, `default map "cave"`},
		{"a map the game's rules refuse", func(c *levelstate.Config) {
			c.Check = func(m level.Map, world *box2d.World) error {
				if len(m.Solids) > 0 {
					return fmt.Errorf("%d shapes, and a solid", world.Counters().ShapeCount)
				}
				return nil
			}
		}, "map pillar: 5 shapes, and a solid"},
	} {
		cfg := config(t)
		c.edit(&cfg)
		if _, err := levelstate.New(cfg); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want an error with %q", c.name, err, c.want)
		}
	}
}

// Maps never change once built, so any number of worlds share them: each keeps its live map in state.
func TestMapsServeAnyNumberOfWorlds(t *testing.T) {
	m := maps(t, config(t))
	one, sc := newWorld(t, m)
	other, _ := newWorld(t, m)
	sc.asks[one.TickNum()+1] = "pillar"
	one.TickN(2)
	other.TickN(2)
	if a, b := state(one).ID, state(other).ID; a != "pillar" || b != "open" {
		t.Fatalf("live maps %q and %q, want pillar in the world that asked and open in the other", a, b)
	}
}

// Change keeps the live map for the rest of the tick. The next tick's first system swaps it in and raises
// the epoch, so every later system sees the new map.
func TestChangeSwapsFirstInTheNextTick(t *testing.T) {
	cfg := config(t)
	w, sc := newWorld(t, maps(t, cfg))
	asked := w.TickNum() + 1
	sc.asks[asked] = "pillar"
	w.Tick()
	if got := state(w); sc.errs[asked] != nil || got.ID != "open" || got.Next != "pillar" || sc.shapes[asked] != 4 {
		t.Fatalf("the tick it asked: error %v, state %+v and %d shapes seen, want open live and pillar next",
			sc.errs[asked], got, sc.shapes[asked])
	}
	w.Tick()
	want := levelstate.Current{ID: "pillar", Hash: sha256.Sum256(cfg.Maps["pillar"]), Epoch: 2}
	if got := state(w); got != want || sc.shapes[asked+1] != 5 {
		t.Errorf("the next tick: state %+v and %d shapes seen, want %+v and pillar's 5", got, sc.shapes[asked+1], want)
	}
}

// Asking for the live map changes nothing.
func TestChangeToTheLiveMapChangesNothing(t *testing.T) {
	cfg := config(t)
	w, sc := newWorld(t, maps(t, cfg))
	sc.asks[w.TickNum()+1] = "open"
	w.TickN(2)
	want := levelstate.Current{ID: "open", Hash: sha256.Sum256(cfg.Maps["open"]), Epoch: 1}
	if got := state(w); got != want {
		t.Errorf("state %+v, want %+v", got, want)
	}
}

// Change refuses a map the build lacks, and leaves state as it was.
func TestChangeRefusesAMapTheBuildLacks(t *testing.T) {
	cfg := config(t)
	w, sc := newWorld(t, maps(t, cfg))
	asked := w.TickNum() + 1
	sc.asks[asked] = "cave"
	w.Tick()
	if err := sc.errs[asked]; err == nil || !strings.Contains(err.Error(), `no map "cave"`) {
		t.Errorf("got %v, want an error", err)
	}
	if got, want := state(w), (levelstate.Current{
		ID: "open", Hash: sha256.Sum256(cfg.Maps["open"]), Epoch: 1,
	}); got != want {
		t.Errorf("state %+v, want %+v", got, want)
	}
}
