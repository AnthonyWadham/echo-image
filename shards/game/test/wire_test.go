package test

import (
	"bytes"
	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/history/past"
	"echo_image/pkg/input"
	"echo_image/shards/game/content"
	"echo_image/shards/game/internal/ability"
	"echo_image/shards/game/internal/ability/cast"
	"echo_image/shards/game/internal/echo"
	"echo_image/shards/game/internal/effect/status"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/player"
	playercomp "echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/projectile"
	"echo_image/shards/game/shard"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"
	"github.com/argus-labs/world-engine/world/wire"
)

// TestWireFixtures pins each payload's bytes in testdata/wire as the shard's codec writes them: World's
// protobuf, by the field numbers world.lock pins. The client checks the same files
// (client/src/game/wire_fixtures.test.ts). A renamed field fails here instead of silently zeroing on
// the other side.
func TestWireFixtures(t *testing.T) {
	catalog := catalogOf(t)
	in := player.Input{Session: 305419896, Frames: world.ListOf(
		playercomp.InputFrame{Seq: 1, MoveX: 1},
		playercomp.InputFrame{
			Seq: 2, MoveX: 0.7071067811865476, MoveY: -0.7071067811865476, AimX: 3.5, AimY: -1.25, Buttons: 1,
			ViewTick: 41.375,
		},
	)}
	samples := []struct {
		name   string
		encode func(*testing.T, *wire.Catalog) []byte
	}{
		{"body_sync", encoded(player.BodySync{
			To:          "alice",
			Tick:        9007199254740993, // 2^53+1, past float64 precision
			TickSeconds: 0.05,
			SimVersion:  "go1.27.1+0123456789abcdef",
			MapID:       "open",
			You: player.YouState{
				Body: 1, Team: 1, X: 1.5, Y: -2, Radius: 0.5,
				InputSession: 4294967295, InputAck: 42, InputQueued: 3, InputCap: 10, InputTarget: 4,
				MoveSpeed: 5, SnapSeconds: 0.6, FadeSeconds: 0.125, Champion: "starter",
				InputHealth: input.Health{Coasts: 7, DroppedFrames: 2, OversizedInputs: 1, FlooredViews: 4294967295},
				Cooldowns: world.ListOf(
					cast.Cooldown{Ability: "bolt", ReadyTick: 9007199254740993},
					cast.Cooldown{Ability: "dash", ReadyTick: 0},
				),
				Effects: world.ListOf(
					status.Entry{Kind: "slow", Tags: interact.CC, Stat: status.MoveSpeed, Value: -4000, Source: 2,
						Start: 9007199254740993, End: 18446744073709551615, Serial: 1, Stacking: status.PerSource},
					status.Entry{Kind: "dash", Tags: interact.EndsOnCC, Pass: interact.Wall, VelX: -12.5, VelY: 16.25,
						Source: 1, Start: 7, End: 13, Serial: 2},
				),
				EffectsNext: 4294967295,
				Shots: world.ListOf(player.ShotState{
					Type: "bolt", Ability: "bolt", Seq: 4294967295, Launch: 1, PrevX: -4.75, PrevY: 2.125, X: -4.25, Y: 1.5,
					VelX: 9, VelY: -12, Radius: 0.15, Remaining: 17.75,
				}),
				EchoDelay: 100,
				Echo:      9007199254740993,
				EchoPath:  world.ListOf(physics2d.Vec2{X: -3.5, Y: 0.25}, physics2d.Vec2{X: -3.25, Y: 0.5}),
			},
			Bodies: world.ListOf(
				player.BodyState{EntityID: 1, PlayerID: 1, Nickname: "Player One", Champion: "starter",
					HP: 62.5, MaxHP: 100},
				player.BodyState{EntityID: 9007199254740993, PlayerID: 2, Nickname: "Échø ✦", Champion: "rook",
					Effects: world.ListOf(status.Shown{Kind: "out", End: 18446744073709551615},
						status.Shown{Kind: "stun", End: 13})},
			),
		})},
		{"echo_sync", encoded(echo.EchoSync{To: "alice", Tick: 7, Echoes: world.ListOf(
			echo.EchoState{EntityID: 3, PlayerID: 1,
				Effects: world.ListOf(status.Shown{Kind: "phase", End: 9007199254740993}), HP: 62.5, MaxHP: 100},
			echo.EchoState{EntityID: 4, PlayerID: 2, MaxHP: 100},
		)})},
		{"ability_sync", encoded(ability.AbilitySync{To: "alice", Tick: 7, Abilities: world.ListOf(
			ability.AbilityState{Body: 1, Slot: 0, Ability: "bolt", ReadyTick: 18446744073709551615},
		)})},
		{"projectile_sync", encoded(projectile.ProjectileSync{To: "alice", Tick: 8, Projectiles: world.ListOf(
			projectile.ProjectileState{EntityID: 18446744073709551615, Type: "bolt", Caster: 4294967295,
				Team: 1, PrevX: -0.5, PrevY: -6.75, X: 0.125, Y: -7.5, Radius: 0.15, Until: 1},
			projectile.ProjectileState{EntityID: 10, Type: "bolt", Caster: 3, Team: 0, PrevX: 2.25, PrevY: 0.5,
				X: 2.5, Y: 1, Radius: 0.15, Until: 0.375, Ended: true, OnTarget: true, Target: 4, OffsetX: -0.625,
				OffsetY: 0.125},
		)})},
		{"projectile_sync_empty", encoded(projectile.ProjectileSync{To: "alice", Tick: 9})},
		{"target_sync", encoded(historyplugin.TargetSync{To: "alice", Tick: 9007199254740993, Targets: world.ListOf(
			historyplugin.TargetState{EntityID: 1, Kind: uint64(interact.Body), Owner: 0, Team: 0, X: 1.5,
				Y: -2, Radius: 0.5, Tags: uint64(interact.Stunned | interact.CC), Until: 1},
			historyplugin.TargetState{EntityID: 18446744073709551615, Kind: uint64(interact.Echo), Owner: 2,
				Team: 1, X: 3, Y: -1.25, Radius: 0.5, Until: 0.625},
		)})},
		{"input", encoded(in)},
	}
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			got := s.encode(t, catalog)
			path := filepath.Join("testdata", "wire", s.name+".pb")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("%s no longer encodes as %s. If intended, run "+
					"`go test ./shards/game/test -run TestWireFixtures -update` and update its type in client/src/game",
					s.name, path)
			}
		})
	}

	// The client's own encoding of the input sample, written by client/src/game/wire_fixtures.test.ts.
	t.Run("input_client", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join("testdata", "wire", "input_client.pb"))
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip("the client writes input_client.pb once it speaks World's protobuf (phase 3 of " +
				"docs/research/world-migration.md)")
		}
		if err != nil {
			t.Fatal(err)
		}
		codec, err := wire.CodecFor[player.Input](catalog)
		if err != nil {
			t.Fatal(err)
		}
		var got player.Input
		if err := codec.Decode(raw, &got); err != nil {
			t.Fatal(err)
		}
		gotFrames, wantFrames := slices.Collect(got.Frames.Values()), slices.Collect(in.Frames.Values())
		if got.Session != in.Session || !reflect.DeepEqual(gotFrames, wantFrames) {
			t.Fatalf("the client's Input decodes as Session %d, Frames %+v; want %d, %+v. Update "+
				"client/src/game/player/input_command.ts, then run "+
				"`UPDATE_FIXTURES=1 bun x vitest run src/game/wire_fixtures.test.ts` in client",
				got.Session, gotFrames, in.Session, wantFrames)
		}
	})
}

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

// encoded encodes v with the catalog's codec for T, as the shard sends it.
func encoded[T any](v T) func(*testing.T, *wire.Catalog) []byte {
	return func(t *testing.T, c *wire.Catalog) []byte {
		t.Helper()
		codec, err := wire.CodecFor[T](c)
		if err != nil {
			t.Fatal(err)
		}
		return codec.Append(nil, &v)
	}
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
