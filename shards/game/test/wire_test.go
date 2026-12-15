package test

import (
	"bytes"
	"echo_image/pkg/history/past"
	"echo_image/shards/game/content"
	"echo_image/shards/game/internal/player"
	"echo_image/shards/game/shard"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"
	"github.com/argus-labs/world-engine/world/replica"
	"github.com/argus-labs/world-engine/world/wire"
)

// The shard's types are the ones world.lock pins, so the server binds its codecs and boots. `world gen`
// finds modules by reading source, so a module it can't see (a method's, say) leaves its types out of
// the lock, and only a bind like the server's shows it.
func TestShardMatchesItsLock(t *testing.T) { catalogOf(t) }

// Every type the game declares that leaves the tick is coded by the codec `world gen` wrote for it, not
// by reflection. Gen writes a module's codecs into the package that declares it, and Definition gives
// the server only the shard package's, so a game type declared in a feature's own module goes
// uncoded. A signal never leaves its tick, so gen writes it none; pkg/ and World's types sit outside
// the shard tree gen writes into.
func TestEveryGameTypeHasAGeneratedCodec(t *testing.T) {
	generated := map[reflect.Type]bool{}
	for _, g := range shard.WireCodecs() {
		generated[g.Type()] = true
	}
	for _, e := range newWorld(t, withFiles(content.FS)).Schema() {
		game := strings.HasPrefix(e.Type.PkgPath(), "echo_image/shards/game/")
		if game && e.Kind != world.KindSignal && !generated[e.Type] {
			t.Errorf("%s has no generated codec: declare it in shard/types.go, then run `go tool world gen`", e.Name)
		}
	}
}

// A client gets echo's syncs and none of World's physics rows. World's physics module makes Transform2D
// and Velocity2D Public, so under any other Interest every client gets every Body's, Echo's and shot's
// pose each tick. worldtest runs no Interest, so this drives World's frame builder on the shard.
func TestClientsGetNoPhysicsRows(t *testing.T) {
	opts, mods := configOf(t, withContent(t))
	sim, err := world.NewWithOptions(opts, mods...)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := shard.WireCatalog(sim.Schema())
	if err != nil {
		t.Fatal(err)
	}
	b, err := replica.NewBuilder(sim, catalog)
	if err != nil {
		t.Fatal(err)
	}
	clients := map[replica.SessionID]*replica.Mirror{}
	connect := func(id world.Identity, interest replica.Interest) *replica.Mirror {
		t.Helper()
		session, err := b.Connect(id, interest)
		if err != nil {
			t.Fatal(err)
		}
		parts, err := b.Baseline(session)
		if err != nil {
			t.Fatal(err)
		}
		m := replica.NewMirror(catalog)
		for _, part := range parts {
			if err := m.Apply(part); err != nil {
				t.Fatal(err)
			}
		}
		clients[session] = m
		return m
	}
	alice := world.PlayerIdentity("alice")
	hers := connect(alice, shard.Interest(sim))
	everything := connect(world.PlayerIdentity("spectator"), replica.Everything{})

	for seq := uint32(1); seq <= 3; seq++ {
		f := frame(seq, 1, 0)
		f.ViewTick = float64(sim.View().Tick()+1) - drawLag
		res, err := sim.Tick(world.Input{Sender: alice, Seq: uint64(seq), Body: inputOf(1, f)})
		if err != nil {
			t.Fatal(err)
		}
		frames, err := b.Build(res)
		if err != nil {
			t.Fatal(err)
		}
		for _, sent := range frames {
			if err := clients[sent.Session].Apply(sent.AppendTo(nil)); err != nil {
				t.Fatal(err)
			}
		}
		if n := replica.Len[physics2d.Transform2D](hers) + replica.Len[physics2d.Velocity2D](hers); n != 0 {
			t.Fatalf("tick %d: alice's client holds %d physics rows", res.Tick, n)
		}
		if syncs := replica.EventsOf[player.BodySync](hers); len(syncs) != 1 || syncs[0].To != alice {
			t.Fatalf("tick %d: alice's client got %d body_syncs, want 1 to her", res.Tick, len(syncs))
		}
	}
	if replica.Len[physics2d.Transform2D](everything) == 0 {
		t.Fatal("a session that sees every entity holds no Transform2D rows, so this test checks nothing")
	}
}

// catalogOf binds the shipped shard's types to its world.lock and generated codecs, as the server does
// before it serves anything.
func catalogOf(t *testing.T) *wire.Catalog {
	t.Helper()
	catalog, err := wire.BindText(newWorld(t, withFiles(content.FS)).Schema(), shard.WireLock(), shard.WireCodecs()...)
	if err != nil {
		t.Fatal(err)
	}
	return catalog
}

// viewFixture is testdata/view.json: targets as a few ticks of syncs show them, and where views across
// those ticks draw each.
type viewFixture struct {
	Syncs []viewSync
	Views []viewDrawn
}

type viewSync struct {
	Tick    uint64
	Targets []viewTarget
}

type viewTarget struct {
	EntityID uint64
	X, Y     float64
	Until    float64
}

type viewDrawn struct {
	View  float64
	Drawn []viewSpot
}

type viewSpot struct {
	EntityID uint64
	X, Y     float64
}

// TestViewFixture pins where a view draws each target, which the client's screen draws by too
// (client/src/engine/render/entity_views.test.ts), to the bit: a frame's shots meet them there. A view
// draws the syncs at past.RowTicks with past.AtView, by entity, and nothing without both syncs, as
// the predictor places them.
func TestViewFixture(t *testing.T) {
	at := func(id uint64, x, y, until float64) viewTarget {
		return viewTarget{EntityID: id, X: x, Y: y, Until: until}
	}
	// 1 walks; 2 is new at tick 12; 3 dies 0.375 into tick 12; 4 dies as tick 11 begins, so it's never
	// drawn, and a new target takes its slot at tick 12, the next generation: drawn where it first is.
	const next = 1<<32 | 4
	fixture := viewFixture{Syncs: []viewSync{
		{10, []viewTarget{at(1, 0, 0, 1), at(3, -1, 2, 1), at(4, 7, 7, 1)}},
		{11, []viewTarget{at(1, 0.1, 0.7, 1), at(3, -2.2, 2.5, 1), at(4, 7, 7, 0)}},
		{12, []viewTarget{at(1, 2.5, 1.3, 1), at(2, 5, 5, 1), at(3, -3, 4.1, 0.375), at(next, -6, 1, 1)}},
		{13, []viewTarget{at(1, 3, 3.3, 1), at(2, 5.5, 4, 1), at(next, -5.5, 1.5, 1)}},
	}}
	syncAt := func(tick uint64) (map[uint64]past.Row, []viewTarget, bool) {
		for _, s := range fixture.Syncs {
			if s.Tick == tick {
				rows := map[uint64]past.Row{}
				for _, x := range s.Targets {
					rows[x.EntityID] = past.Row{Tick: tick, Center: box2d.Vec2{X: x.X, Y: x.Y}, Until: x.Until}
				}
				return rows, s.Targets, true
			}
		}
		return nil, nil, false
	}
	// Before the first two syncs, through each tick's middle and end, at a death, and past the newest.
	for _, view := range []float64{9.75, 10, 10.3, 11, 11.2, 11.375, 11.5, 12, 12.7, 13, 13.25} {
		drawn := viewDrawn{View: view, Drawn: []viewSpot{}}
		a, b := past.RowTicks(view)
		older, _, hasOlder := syncAt(a)
		newer, targets, _ := syncAt(b)
		if !hasOlder {
			targets = nil
		}
		for _, x := range targets {
			o, ok := older[x.EntityID]
			if row, ok := past.AtView(o, ok, newer[x.EntityID], view); ok {
				drawn.Drawn = append(drawn.Drawn, viewSpot{EntityID: x.EntityID, X: row.Center.X, Y: row.Center.Y})
			}
		}
		fixture.Views = append(fixture.Views, drawn)
	}
	got, err := json.MarshalIndent(fixture, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", "view.json")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s no longer matches how a view draws (%v). If intended, run "+
			"`go test ./shards/game/test -run TestViewFixture -update`, then make the client's draw match", path, err)
	}
}
