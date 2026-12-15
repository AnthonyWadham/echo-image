package test

import (
	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/level"
	"echo_image/pkg/level/bake"
	"echo_image/pkg/timestep"
	"echo_image/shards/game/content"
	"echo_image/shards/game/internal/ability"
	"echo_image/shards/game/internal/ability/cast"
	abilitycomp "echo_image/shards/game/internal/ability/component"
	"echo_image/shards/game/internal/ability/hooks"
	"echo_image/shards/game/internal/arena"
	"echo_image/shards/game/internal/echo"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/player"
	playercomp "echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/projectile"
	"echo_image/shards/game/internal/projectile/flight"
	"echo_image/shards/game/shard"
	"encoding/json"
	"flag"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"
	"github.com/argus-labs/world-engine/world/worldtest"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

func inputOf(session uint32, frames ...playercomp.InputFrame) player.Input {
	return player.Input{Session: session, Frames: world.ListOf(frames...)}
}

func frame(seq uint32, x, y float64) playercomp.InputFrame {
	return playercomp.InputFrame{Seq: seq, MoveX: x, MoveY: y}
}

// tuningOf reads the shipped tuning for T as the shard loads it, so tests follow the real numbers.
func tuningOf[T content.File](t testing.TB) T {
	t.Helper()
	v, err := content.Load[T](content.FS)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// setup is what a test world boots: the shard's modules on its content, metered by meters, plus fx's
// system when it has one, and obs told of each tick when set.
type setup struct {
	files  fs.FS
	meters metric.MeterProvider
	fx     *emitter
	obs    world.Observer
}

// withContent is the shard with each patch deep-merged into the shipped content file it names, in
// order, so a test can add a shot type or a champion. Objects merge, and anything else replaces.
func withContent(t testing.TB, patches ...map[string]string) setup {
	t.Helper()
	return withFiles(patched(t, patches...))
}

// withFiles is the shard with files in place of the shipped content.
func withFiles(files fs.FS) setup { return setup{files: files, meters: noop.NewMeterProvider()} }

// newWorld boots s's shard as main does, at this build's tick rate and in its stages, in a harness that
// checks every tick against a second copy.
func newWorld(t testing.TB, s setup) *worldtest.Harness {
	t.Helper()
	c, err := shard.LoadCatalog(s.files)
	if err != nil {
		t.Fatal(err)
	}
	opts, mods, err := world.SimulationConfig(shard.Definition(c, s.meters))
	if err != nil {
		t.Fatal(err)
	}
	opts.TickRate, opts.Stages, opts.Observer = timestep.Rate, shard.Stages, s.obs
	if s.fx != nil {
		mods = append(mods, world.Module("fx", world.Stage(shard.Move, world.System(castSystem{Plan: s.fx}))))
	}
	w := worldtest.NewWithOptions(t, opts, mods...)
	if s.fx != nil {
		s.fx.w = w
	}
	return w
}

// onOpen has world tests play the open map, so a new shipped map moves none of them.
var onOpen = map[string]string{"arena/tuning.json": `{"maps": ["open"], "default_map": "open"}`}

// patched is the content withContent registers, on the open map, which a predictor can load too.
func patched(t testing.TB, patches ...map[string]string) content.Overlay {
	t.Helper()
	docs := map[string]map[string]any{}
	for _, files := range append([]map[string]string{onOpen}, patches...) {
		for file, patch := range files {
			if docs[file] == nil {
				raw, err := content.FS.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				var doc map[string]any
				if err := json.Unmarshal(raw, &doc); err != nil {
					t.Fatal(err)
				}
				docs[file] = doc
			}
			var add map[string]any
			if err := json.Unmarshal([]byte(patch), &add); err != nil {
				t.Fatalf("patch for %s: %v", file, err)
			}
			merge(docs[file], add)
		}
	}
	files := content.Overlay{}
	for file, doc := range docs {
		var err error
		if files[file], err = json.Marshal(doc); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

// deepWindow lets a shot's view go back 0.4 s (test content), for tests that draw bob from well before
// he moved.
var deepWindow = map[string]string{"history/tuning.json": `{"window": {"interpolation_seconds": 0.1,
	"queue_seconds": 0.05, "ping_seconds": 0.25}}`}

// effectKinds are the effect kinds tests put on things through an emitter. No ability uses them yet, so
// they stay out of the shipped content.
var effectKinds = map[string]string{"effect/tuning.json": `{"kinds": {
	"phase": {"passes": ["wall"], "stacking": "merge"},
	"stun":  {"tags": ["stunned", "cc"], "ends": ["ends_on_cc"], "blocked_by": ["unstoppable"], "stacking": "merge"},
	"slow":  {"tags": ["cc"], "stat": "move_speed", "blocked_by": ["unstoppable"], "stacking": "per_source"}}}`}

func merge(dst, src map[string]any) {
	for k, v := range src {
		if sub, ok := v.(map[string]any); ok {
			if d, ok := dst[k].(map[string]any); ok {
				merge(d, sub)
				continue
			}
		}
		dst[k] = v
	}
}

// sentTo returns the T the last tick sent to player, failing if any T was sent to no one or player
// didn't get exactly one. Every sync event names its player in its To field, which its module routes
// it by.
func sentTo[T any](t *testing.T, w *worldtest.Harness, playerID string) T {
	t.Helper()
	var found []T
	for _, sent := range worldtest.Events[T](w) {
		switch reflect.ValueOf(sent).FieldByName("To").Interface().(world.Identity) {
		case "":
			t.Fatalf("a %T was sent to no one; it must be sent per player", sent)
		case w.Player(playerID):
			found = append(found, sent)
		}
	}
	if len(found) != 1 {
		t.Fatalf("want 1 %T for %s, got %d", *new(T), playerID, len(found))
	}
	return found[0]
}

func bodiesFor(t *testing.T, w *worldtest.Harness, playerID string) player.BodySync {
	t.Helper()
	return sentTo[player.BodySync](t, w, playerID)
}

// body is a player's own Body as its body_sync shows it: what its row lacks, and its row from You.
type body struct {
	player.BodyState
	Team   uint8
	X, Y   float64
	Radius float64
}

// yourBody returns the receiving player's own Body.
func yourBody(t *testing.T, s player.BodySync) body {
	t.Helper()
	for _, b := range s.Bodies.All() {
		if b.EntityID == s.You.Body {
			return body{BodyState: b, Team: s.You.Team, X: s.You.X, Y: s.You.Y, Radius: s.You.Radius}
		}
	}
	t.Fatalf("your Body %d is not in the state", s.You.Body)
	return body{}
}

// requireMoved fails unless the Body moved exactly one tick of full-speed input along (dx, dy).
func requireMoved(t *testing.T, before, after player.BodySync, dx, dy float64) {
	t.Helper()
	b0, b1 := yourBody(t, before), yourBody(t, after)
	step := after.You.MoveSpeed * after.TickSeconds
	const eps = 1e-4
	// Written as !(within) so a NaN position fails too.
	if !(math.Abs(b1.X-b0.X-dx*step) <= eps && math.Abs(b1.Y-b0.Y-dy*step) <= eps) {
		t.Fatalf("moved (%.4f, %.4f), want (%.4f, %.4f)", b1.X-b0.X, b1.Y-b0.Y, dx*step, dy*step)
	}
}

// client sends one input frame per call, numbering them the way the Unity client does. Its screen
// draws others back ticks behind the server, so each frame's view is that far before the tick it
// applies at.
type client struct {
	w       *worldtest.Harness
	id      string
	session uint32
	seq     uint32
	back    float64
}

// next is f numbered as c's next frame, with its view.
func (c *client) next(f playercomp.InputFrame) playercomp.InputFrame {
	f.Seq, f.ViewTick = c.seq+1, float64(nextTick(c.w))-c.back
	return f
}

// send numbers f, gives it its view and sends it, and returns it as sent.
func (c *client) send(f playercomp.InputFrame) playercomp.InputFrame {
	f = c.next(f)
	c.seq = f.Seq
	c.w.Send(c.w.Player(c.id), inputOf(c.session, f))
	return f
}

// restart is c's client starting over: a new session, counting from 1 again.
func (c *client) restart() { c.session, c.seq = c.session+1, 0 }

func (c *client) move(x, y float64) { c.send(playercomp.InputFrame{MoveX: x, MoveY: y}) }

// cast holds the button for kit slot, aiming (aimX, aimY), and returns the frame's Seq.
func (c *client) cast(slot int, aimX, aimY float64) uint32 {
	return c.send(playercomp.InputFrame{AimX: aimX, AimY: aimY, Buttons: 1 << slot}).Seq
}

// fire casts kit slot 0.
func (c *client) fire(aimX, aimY float64) uint32 { return c.cast(0, aimX, aimY) }

// drawLag is how far behind the server a client draws, in ticks: its interpolation delay and some ping,
// 0.125 s.
const drawLag = 0.125 * physics.ServerTickRateHz

// nextTick is the number of the tick w runs next, which applies what a test sends now.
func nextTick(w *worldtest.Harness) uint64 { return uint64(w.TickNum()) + 1 }

// ticks is seconds in whole ticks at this build's rate, so a test states its times in seconds.
func ticks(seconds float64) int { return timestep.Ticks(seconds) }

// kit returns the ability IDs of the champion dev Bodies play, slot 0 first.
func kit(t *testing.T) []string {
	t.Helper()
	return tuningOf[ability.AbilityTuning](t).Kits[tuningOf[player.MovementTuning](t).DevChampion]
}

// primary returns the tuning of the ability in kit slot 0 and of the shot it launches.
func primary(t *testing.T) (cast.Def, flight.Shot) {
	t.Helper()
	id := kit(t)[0]
	def := tuningOf[ability.AbilityTuning](t).Abilities[id]
	hook, err := hooks.Bind(def.Hook, def.Params)
	if err != nil || len(hook.Refs.Shots) != 1 {
		t.Fatalf("kit slot 0 holds %q, which launches no one shot (%v)", id, err)
	}
	return def, tuningOf[projectile.ProjectileTuning](t).Shots[hook.Refs.Shots[0]]
}

// duel has alice and bob take their Bodies (on opposite teams), standing still.
func duel(t *testing.T) (w *worldtest.Harness, alice, bob *client) {
	t.Helper()
	w = newWorld(t, withContent(t))
	alice, bob = claim(t, w)
	return w, alice, bob
}

// claim has alice and bob take their Bodies in w (on opposite teams), standing still.
func claim(t *testing.T, w *worldtest.Harness) (alice, bob *client) {
	t.Helper()
	alice = &client{w: w, id: "alice", session: 1, back: drawLag}
	bob = &client{w: w, id: "bob", session: 1, back: drawLag}
	alice.move(0, 0)
	bob.move(0, 0)
	w.Tick()
	if yourBody(t, bodiesFor(t, w, "alice")).Team == yourBody(t, bodiesFor(t, w, "bob")).Team {
		t.Fatal("alice and bob are on the same team")
	}
	return alice, bob
}

// join has player take the next free Body in w, standing still. The dev roster's order sets its team.
func join(t *testing.T, w *worldtest.Harness, player string) *client {
	t.Helper()
	c := &client{w: w, id: player, session: 1, back: drawLag}
	c.move(0, 0)
	w.Tick()
	yourBody(t, bodiesFor(t, w, player))
	return c
}

// twoVsTwo is a 2v2 (test content), with patches on top: a dev roster of four, on a map where carol
// starts on alice's team 2 m in front of her, and dave on bob's 2 m in front of him. After claim, carol
// and dave join.
func twoVsTwo(t testing.TB, patches ...map[string]string) content.Overlay {
	t.Helper()
	roster := map[string]string{"player/tuning.json": `{"dev_spawns": [{"team": 0}, {"team": 1}, {"team": 0},
		{"team": 1}]}`}
	m := openMap(t)
	m.Objects = []level.Object{spawnAt(0, -5, 0), spawnAt(0, -3, 0), spawnAt(1, 5, 0), spawnAt(1, 3, 0)}
	return onMap(t, patched(t, append([]map[string]string{roster}, patches...)...), m)
}

// skirmish is a 3v3 that fights on (test content: no Echo dies) in w, timed by obs when set. Each
// step, every player walks up or down and holds fire at the other side.
func skirmish(tb testing.TB, obs world.Observer) (w *worldtest.Harness, step func()) {
	tb.Helper()
	files := patched(tb, map[string]string{
		"player/tuning.json": `{"dev_spawns": [{"team": 0}, {"team": 1}, {"team": 0}, {"team": 1}, {"team": 0},
			{"team": 1}], "champions": {"starter": {"max_hp": 1e9}}}`,
	})
	m := openMap(tb)
	m.Objects = []level.Object{
		spawnAt(0, -5, 0), spawnAt(0, -5, 3), spawnAt(0, -5, -3), spawnAt(1, 5, 0), spawnAt(1, 5, 3), spawnAt(1, 5, -3),
	}
	s := withFiles(onMap(tb, files, m))
	s.obs = obs
	w = newWorld(tb, s)
	w.DisableShadow() // a tick of the shard alone, not the harness's check
	var players []*client
	for _, id := range []string{"a1", "b1", "a2", "b2", "a3", "b3"} {
		players = append(players, &client{w: w, id: id, session: 1, back: drawLag})
		players[len(players)-1].move(0, 0)
	}
	w.Tick()
	n := 0
	return w, func() {
		dy := float64(1 - 2*(n/ticks(1)%2))
		for i, p := range players {
			p.send(playercomp.InputFrame{MoveY: dy, AimX: float64(1 - 2*(i%2)), Buttons: 1})
		}
		w.Tick()
		n++
	}
}

// BenchmarkTick is a 3v3 tick at this build's rate (-tags rate60 for 60 Hz), with what each system
// and the commit take of it in µs/<system>.
func BenchmarkTick(b *testing.B) {
	timer := &systemTimer{}
	w, step := skirmish(b, timer)
	for range ticks(5) { // shots in flight, Echoes on their trails
		step()
	}
	systems := w.Schedule()
	timer.spent = make([]time.Duration, len(systems))
	b.ReportAllocs()
	for b.Loop() {
		step()
	}
	perTick := func(d time.Duration) float64 { return float64(d) / 1e3 / float64(b.N) }
	for i, s := range systems {
		b.ReportMetric(perTick(timer.spent[i]), "µs/"+s.Name)
	}
	b.ReportMetric(perTick(timer.commit), "µs/commit")
}

// systemTimer sums the time each scheduled system and each commit take, once spent is sized to the
// schedule.
type systemTimer struct {
	start  time.Time
	spent  []time.Duration // by index in the schedule
	commit time.Duration
}

func (*systemTimer) TickBegin(world.TickNum)                  {}
func (o *systemTimer) SystemBegin(int, bool)                  { o.start = time.Now() }
func (o *systemTimer) CommitBegin()                           { o.start = time.Now() }
func (*systemTimer) TickEnd(world.TickNum, world.TickOutcome) {}

func (o *systemTimer) SystemEnd(i int, init bool) {
	if !init && i < len(o.spent) {
		o.spent[i] += time.Since(o.start)
	}
}

func (o *systemTimer) CommitEnd() {
	if o.spent != nil {
		o.commit += time.Since(o.start)
	}
}

// A 3v3 tick allocates no more than its ceiling, so a rise in cost shows before it ships. Allocation
// counts, unlike times, don't depend on the machine. Raise a ceiling only for a known reason.
func TestTickAllocations(t *testing.T) {
	_, step := skirmish(t, nil)
	for range ticks(5) {
		step()
	}
	const ceiling = 500.0 // measured 391 at 20 Hz and 388 at 60 Hz
	if got := testing.AllocsPerRun(ticks(2), step); got > ceiling {
		t.Fatalf("a 3v3 tick allocates %.0f times, past its ceiling of %.0f", got, ceiling)
	}
}

// A world that drops its derived resources and rebuilds them from its tables, as a host does on each
// snapshot tick, plays on in the same state as one that never did. Restore drops them as a snapshot does.
func TestRebuildChangesNoState(t *testing.T) {
	kept, keptStep := skirmish(t, nil)
	rebuilt, rebuiltStep := skirmish(t, nil)
	every := ticks(0.25) // sooner than Box2D lets a still body sleep (half a second)
	for i := 1; i <= ticks(3); i++ {
		keptStep()
		rebuiltStep()
		if i%every == 0 {
			rebuilt.Restore(rebuilt.Checkpoint())
		}
		if kept.Digest() != rebuilt.Digest() {
			t.Fatalf("tick %d: a rebuilt world's digest is %016x, one never rebuilt has %016x", kept.TickNum(),
				rebuilt.Digest(), kept.Digest())
		}
	}
}

// echoOf returns the Echo of the player who owns the Body in s, as viewer sees it.
func echoOf(t *testing.T, w *worldtest.Harness, viewer string, owner body) echoSeen {
	t.Helper()
	for _, e := range sentTo[echo.EchoSync](t, w, viewer).Echoes.All() {
		if e.PlayerID == owner.PlayerID {
			r := rowOf(t, w, viewer, e.EntityID)
			return echoSeen{EchoState: e, Owner: r.Owner, Team: r.Team, X: r.X, Y: r.Y, Radius: r.Radius, Tags: interact.Tags(r.Tags),
				Until: r.Until}
		}
	}
	t.Fatalf("no Echo for player %d", owner.PlayerID)
	return echoSeen{}
}

// rowOf is the row viewer's target_sync shows of the Body or Echo id.
func rowOf(t *testing.T, w *worldtest.Harness, viewer string, id uint64) historyplugin.TargetState {
	t.Helper()
	for r := range sentTo[historyplugin.TargetSync](t, w, viewer).Targets.Values() {
		if r.EntityID == id {
			return r
		}
	}
	t.Fatalf("%s's target_sync has no row of entity %d", viewer, id)
	return historyplugin.TargetState{}
}

// echoSeen is an Echo as a viewer's syncs show it: what its row lacks, and its row.
type echoSeen struct {
	echo.EchoState
	Owner  uint64
	Team   uint8
	X, Y   float64
	Radius float64
	Tags   interact.Tags
	Until  float64
}

// moveFor sends c's direction for n ticks, then stops it.
func moveFor(w *worldtest.Harness, c *client, x, y float64, n int) {
	for range n {
		c.move(x, y)
		w.Tick()
	}
	c.move(0, 0)
	w.Tick()
}

// shots returns the shots in flight that viewer sees.
func shots(t *testing.T, w *worldtest.Harness, viewer string) []projectile.ProjectileState {
	t.Helper()
	all := slices.Collect(sentTo[projectile.ProjectileSync](t, w, viewer).Projectiles.Values())
	return slices.DeleteFunc(all, func(s projectile.ProjectileState) bool { return s.Ended })
}

// touching reports whether shot s ended touching a circle of radius r at (x, y). Box2D stops a cast a
// slop short.
func touching(s projectile.ProjectileState, x, y, r float64) bool {
	return math.Abs(math.Hypot(s.X-x, s.Y-y)-(s.Radius+r)) <= 2*box2d.LinearSlop && s.Until > 0 && s.Until <= 1
}

// flyFor ticks n times with no input.
func flyFor(w *worldtest.Harness, n int) {
	for range n {
		w.Tick()
	}
}

// Content fails the boot when a key is unknown (a typo would load as 0), repeated or in the wrong case
// (a copied row would replace the first), an ID one file names is missing
// from another, or a map breaks the game's rules, so every boot, test or shard, checks the content it runs.
func TestBadContentFailsTheBoot(t *testing.T) {
	for _, c := range []struct{ name, file, patch, want string }{
		{"typo key", "ability/tuning.json", `{"abilities": {"bolt": {"cooldown_secnds": 2}}}`, "cooldown_secnds"},
		{"typo nested key", "area/tuning.json", `{"kinds": {"anticamp": {"rules": [{"damage_per_secnd": 9}]}}}`,
			"damage_per_secnd"},
		{"champion without an Echo", "player/tuning.json",
			`{"champions": {"rook": {"move_speed": 5, "radius": 0.5, "max_hp": 100}}}`, `champion "rook" has no Echo`},
		{"Echo of no champion", "echo/tuning.json", `{"champions": {"rook": {"delay_seconds": 2}}}`,
			`Echo "rook" belongs to no champion`},
		{"unknown Echo area", "echo/tuning.json", `{"champions": {"starter": {"area": "aera"}}}`,
			`unknown area kind "aera"`},
		{"unknown Echo death effect", "echo/tuning.json", `{"death_effect": "dead"}`, `unknown effect kind "dead"`},
		{"unknown Body death effect", "player/tuning.json", `{"death_effect": "dead"}`, `a Body's death_effect`},
		{"champion with no HP", "player/tuning.json", `{"champions": {"starter": {"max_hp": 0}}}`, "max_hp"},
		{"unknown shot", "ability/tuning.json", `{"abilities": {"bolt": {"params": {"shot": "blot"}}}}`,
			`unknown shot "blot"`},
		{"unknown dev champion", "player/tuning.json", `{"dev_champion": "rook"}`, `dev_champion "rook"`},
		{"input queue with no calm time", "player/tuning.json", `{"queue_calm_seconds": 0}`, "queue_calm_seconds"},
		{"input queue that never calms", "player/tuning.json", `{"queue_calm_seconds": -1}`, "queue_calm_seconds"},
		{"negative input timeout", "player/tuning.json", `{"input_timeout_seconds": -1}`, "input_timeout_seconds"},
		{"window that favors no ping", "history/tuning.json", `{"window": {"ping_seconds": 0}}`, "ping_seconds"},
		{"window with a negative ping", "history/tuning.json", `{"window": {"ping_seconds": -1}}`, "every part >= 0"},
		{"payload with no relations", "projectile/tuning.json",
			`{"shots": {"bolt": {"meets": [{"kinds": ["echo"], "do": "stop", "payload": true}]}}}`, "names no relations"},
		{"rule for shots meeting shots", "projectile/tuning.json",
			`{"shots": {"bolt": {"meets": [{"kinds": ["shot"], "do": "stop"}]}}}`, "names a kind a shot never meets"},
		{"default map not listed", "arena/tuning.json", `{"default_map": "cave"}`, `default map "cave"`},
		{"listed map with no file", "arena/tuning.json", `{"maps": ["open", "cave"]}`, "cave.level.json"},
		{"map that doesn't decode", "arena/open.level.json", `{"format": 2}`, "map open: level: format 2"},
		{"map short of spawns", "player/tuning.json", `{"dev_spawns": [{"team": 0}, {"team": 0}]}`,
			"map open: arena: team 0 has spawns for 1 of its 2 players"},
		{"champion too big for a map", "player/tuning.json",
			`{"champions": {"rook": {"move_speed": 5, "radius": 60, "max_hp": 100}}}`,
			"map open: arena: the first spawn, at (-5, 0), has no room for a Body"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := shard.CheckContent(patched(t, map[string]string{c.file: c.patch}))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("loaded with error %v, want one naming %s", err, c.want)
			}
		})
	}
	edgeless := openMap(t)
	edgeless.Edges = nil
	if err := shard.CheckContent(onMap(t, content.Overlay{}, edgeless)); err == nil ||
		!strings.Contains(err.Error(), "map test: arena: a Body walks off the map") {
		t.Fatalf("a map with no edge loaded with error %v", err)
	}
	raw, err := content.FS.ReadFile("projectile/tuning.json")
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string]string{
		"repeated key":   strings.Replace(string(raw), `"shots": {`, `"shots": {"bolt": {}, `, 1),
		"wrong-case key": strings.Replace(string(raw), `"shots"`, `"Shots"`, 1),
	} {
		if err := shard.CheckContent(content.Overlay{"projectile/tuning.json": []byte(file)}); err == nil {
			t.Errorf("a file with a %s loaded", name)
		}
	}
	if err := shard.CheckContent(content.FS); err != nil {
		t.Fatalf("the shipped content fails: %v", err)
	}
}

// mapsDir holds the maps' Tiled sources and the game's Tiled project.
const mapsDir = "../../../maps"

// Every map that ships is baked from its Tiled source in maps/, by the rules a shard boots with, and the
// Tiled project there is the game's schema. After a map is edited in Tiled, `moon run echo:bake` rebakes
// them (go test ./shards/game/test -run TestMapsAreBaked -update).
func TestMapsAreBaked(t *testing.T) {
	movement := tuningOf[player.MovementTuning](t)
	c := bake.Config{Schema: arena.Schema(), Edges: []string{"bounds"}, Fills: map[string]string{"wall": "fill"},
		Check: arena.Rules(movement.DevPlayers(), movement.Radii())}
	listed := tuningOf[arena.ArenaTuning](t).Maps
	sources, err := filepath.Glob(filepath.Join(mapsDir, "*.tmj"))
	if err != nil {
		t.Fatal(err)
	}
	for i, path := range sources {
		sources[i] = strings.TrimSuffix(filepath.Base(path), ".tmj")
	}
	if want := slices.Sorted(slices.Values(listed)); !slices.Equal(sources, want) {
		t.Errorf("maps/ has sources for %v, want one for each map arena/tuning.json lists: %v", sources, want)
	}
	for _, id := range listed {
		tmj, err := os.ReadFile(filepath.Join(mapsDir, id+".tmj"))
		if err != nil {
			t.Error(err)
			continue
		}
		data, err := bake.Bake(id, tmj, c)
		if err != nil {
			t.Error(err)
			continue
		}
		baked(t, filepath.Join("..", "content", "arena", id+".level.json"), data)
	}
	project, err := bake.Project(c)
	if err != nil {
		t.Fatal(err)
	}
	baked(t, filepath.Join(mapsDir, "echo.tiled-project"), project)
}

// baked fails unless the file at path holds data, or writes it there with -update.
func baked(t *testing.T, path string, data []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if have, err := os.ReadFile(path); err != nil || string(have) != string(data) {
		t.Errorf("%s is stale (%v): `moon run echo:bake` rebakes it", path, err)
	}
}

// The map a tick's state names is live before any system reads it: levelstate's system runs first.
func TestMapIsLiveFirstInTheTick(t *testing.T) {
	systems := newWorld(t, withFiles(content.FS)).Schedule()
	if len(systems) == 0 || systems[0].Module != "levelstate" {
		t.Fatalf("a tick runs %v first, want a levelstate system", systems[0].Name)
	}
}

// Every recorder and sync reads the tick's final state: each runs in the publish stage, after every
// writer, from history's RecordSystem to combat's DeathSystem, the one system there that changes the
// world.
func TestReadersRunInPublish(t *testing.T) {
	name := func(s world.ScheduledSystem) string { return s.Type.Name() }
	reader := func(s world.ScheduledSystem) bool {
		return strings.HasSuffix(name(s), "RecordSystem") || strings.HasSuffix(name(s), "SyncSystem")
	}
	var publish []world.ScheduledSystem
	for _, s := range newWorld(t, withFiles(content.FS)).Schedule() {
		switch {
		case s.Stage == shard.Publish:
			publish = append(publish, s)
		case reader(s) || name(s) == "DeathSystem":
			t.Errorf("%s runs in %s, before publish", s.Name, s.Stage)
		}
	}
	if len(publish) < 2 || name(publish[0]) != "RecordSystem" || name(publish[len(publish)-1]) != "DeathSystem" {
		t.Fatalf("publish runs %v, want history's RecordSystem first and combat's DeathSystem last", publish)
	}
	for _, s := range publish[1 : len(publish)-1] {
		if !reader(s) {
			t.Errorf("%s runs in publish, where only recorders and syncs come before DeathSystem", s.Name)
		}
	}
}

// Each intent's pushers run before the one system that drains its queue, and each signal's senders
// before its receivers, so nothing waits a tick for its reader. (World checks only that a sender runs
// before some receiver.)
func TestSendersRunBeforeTheirReceivers(t *testing.T) {
	last, first := map[string]world.ScheduledSystem{}, map[string]world.ScheduledSystem{}
	order := map[string]int{}
	for i, s := range newWorld(t, withFiles(content.FS)).Schedule() {
		order[s.Name] = i
		for _, v := range slices.Concat(s.Sends, s.Pushes) {
			last[v] = s
		}
		for _, v := range slices.Concat(s.Recvs, s.Drains) {
			if _, ok := first[v]; !ok {
				first[v] = s
			}
		}
	}
	if len(first) == 0 {
		t.Fatal("no system receives a signal or drains a queue")
	}
	for v, recv := range first {
		if send, ok := last[v]; ok && order[send.Name] > order[recv.Name] {
			t.Errorf("%s sends %s after %s receives it", send.Name, v, recv.Name)
		}
	}
}

// spawnOf is where the dev roster's Body i starts on the shipped default map, and its radius, known
// before boot so a test can put its map's walls around it. Players claim Bodies in roster order: alice's
// is 0, bob's 1.
func spawnOf(t *testing.T, i int) (box2d.Vec2, float64) {
	t.Helper()
	tuning := tuningOf[player.MovementTuning](t)
	team, before := tuning.DevSpawns[i].Team, 0 // Bodies of its team before it
	for _, d := range tuning.DevSpawns[:i] {
		if d.Team == team {
			before++
		}
	}
	return arena.Spawns(openMap(t))[team][before], tuning.Champions[tuning.DevChampion].Radius
}

// openMap is the shipped open map, which world tests play: a 100 x 100 m edge with nothing inside, and a
// spawn each side of the centre.
func openMap(t testing.TB) level.Map {
	t.Helper()
	data, err := content.FS.ReadFile("arena/open.level.json")
	if err != nil {
		t.Fatal(err)
	}
	m, err := level.Decode(data, arena.Schema())
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// openWith is the open map with solids in place of its own: a test map inside its edge, where Bodies
// start as they do there.
func openWith(t testing.TB, solids ...level.Solid) level.Map {
	t.Helper()
	m := openMap(t)
	m.Solids = solids
	return m
}

// spawnAt is a spawn of team at (x, y), for a test map.
func spawnAt(team uint8, x, y float64) level.Object {
	return level.Object{Type: "spawn", At: mapPoint(x, y), Props: arena.Spawn{Team: team}}
}

// wall is a box wall that blocks Bodies and shots, for a test map.
func wall(center, half box2d.Vec2) level.Solid { return mapBox("wall", center, half) }

// mapBox is a box of a map kind (wall, or bounds: the map edge), for a test map. Like every map shape it
// masks all bits, so each query's mask decides whether it stops there. Its corners round to the map
// file's grid.
func mapBox(kind string, center, half box2d.Vec2) level.Solid {
	var corners []box2d.Vec2
	for _, c := range [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		p := mapPoint(center.X+c[0]*half.X, center.Y+c[1]*half.Y)
		corners = append(corners, p.Vec2())
	}
	hull := box2d.ComputeHull(corners) // a file holds a polygon in its hull's order
	points := make([]level.Point, hull.Count)
	for i := range points {
		points[i] = mapPoint(hull.Points[i].X, hull.Points[i].Y)
	}
	return level.Solid{Kind: kind, Polygon: points}
}

// mapPoint is (x, y) in a map file's units, rounded.
func mapPoint(x, y float64) level.Point {
	return level.Point{int32(math.Round(x * level.Unit)), int32(math.Round(y * level.Unit))}
}

// mapLoop is a loop of a map kind through points (x, y), for a test map: an outline winds
// counter-clockwise, an edge clockwise.
func mapLoop(kind string, points [][2]float64) level.Loop {
	l := level.Loop{Kind: kind}
	for _, p := range points {
		l.Points = append(l.Points, mapPoint(p[0], p[1]))
	}
	return l
}

// onMap is files with m, a test map, live at boot in place of the shipped maps.
func onMap(t testing.TB, files content.Overlay, m level.Map) content.Overlay {
	t.Helper()
	m.Solids, m.Outlines, m.Edges = slices.Clone(m.Solids), slices.Clone(m.Outlines), slices.Clone(m.Edges)
	m.Objects = slices.Clone(m.Objects)
	src := uint32(0)
	for i := range m.Solids {
		src++
		m.Solids[i].Src = src
	}
	for _, loops := range [][]level.Loop{m.Outlines, m.Edges} {
		for i := range loops {
			src++
			loops[i].Src = src
		}
	}
	for i := range m.Objects {
		src++
		m.Objects[i].ID = src
	}
	data, err := level.Encode(m, arena.Schema())
	if err != nil {
		t.Fatal(err)
	}
	files = maps.Clone(files)
	files["arena/tuning.json"] = []byte(`{"maps": ["test"], "default_map": "test"}`)
	files["arena/test.level.json"] = data
	return files
}

// duelOn is duel on the shipped map with solids in place of its own.
func duelOn(t *testing.T, solids ...level.Solid) (w *worldtest.Harness, alice, bob *client) {
	t.Helper()
	w = newWorld(t, withFiles(onMap(t, content.Overlay{}, openWith(t, solids...))))
	alice, bob = claim(t, w)
	return w, alice, bob
}

// fxDuelOn is fxDuel on the shipped map with solids in place of its own.
func fxDuelOn(t *testing.T, solids ...level.Solid) (w *worldtest.Harness, alice, bob *client, fx *emitter) {
	t.Helper()
	fx = &emitter{}
	files := onMap(t, patched(t, effectKinds), openWith(t, solids...))
	w = newWorld(t, withEmitter(withFiles(files), fx))
	alice, bob = claim(t, w)
	return w, alice, bob, fx
}

// radiusOf returns the radius of b's collider circle.
func radiusOf(t *testing.T, w *worldtest.Harness, b body) float64 {
	t.Helper()
	return get[physics2d.PhysicsBody2D](t, w, world.Entity(b.EntityID)).Shapes.At(0).Radius
}

// get reads e's T, failing if e has none.
func get[T any](t *testing.T, w *worldtest.Harness, e world.Entity) T {
	t.Helper()
	v, ok := worldtest.Get[T](w, e)
	if !ok {
		t.Fatalf("entity %v has no %T", e, v)
	}
	return v
}

// with returns the entities that have a T, in spawn order. Every entity the game spawns is the host's.
func with[T any](w *worldtest.Harness) []world.Entity {
	return slices.DeleteFunc(w.OwnedBy(world.HostIdentity), func(e world.Entity) bool { return !worldtest.Has[T](w, e) })
}

// emitter sends what a test asks for in the next tick, as other systems would: intents to their owners'
// queues, which each owner drains that tick, and casts to the hooks. An effect then applies from the
// tick after that; damage and heals apply that tick.
type emitter struct {
	w     *worldtest.Harness
	casts map[world.TickNum][]abilitycomp.AbilityCast
}

// castSystem sends the casts fx holds for this tick, at the end of the move stage, as CastSystem does
// before it. A plan by tick number gives the harness's second world the same casts.
type castSystem struct {
	Plan  *emitter
	Casts world.Send[abilitycomp.AbilityCast]
}

func (s castSystem) Run(t world.Tick) {
	for _, c := range s.Plan.casts[t.Number] {
		s.Casts.Send(c)
	}
}

// cast sends c in the next tick.
func (e *emitter) cast(c abilitycomp.AbilityCast) {
	if e.casts == nil {
		e.casts = map[world.TickNum][]abilitycomp.AbilityCast{}
	}
	next := e.w.TickNum() + 1
	e.casts[next] = append(e.casts[next], c)
}

// send sends r to its owner's queue in the next tick.
func send[R any](e *emitter, r R) { worldtest.PushQueue(e.w, r) }

// effect sends in for b.
func (e *emitter) effect(b body, in effectcomp.EffectIntent) {
	in.Target = b.EntityID
	send(e, in)
}

// withEmitter is s plus fx, so the casts fx holds run.
func withEmitter(s setup, fx *emitter) setup {
	s.fx = fx
	return s
}

// fxDuel is duel, plus fx to emit effects, damage and heals.
func fxDuel(t *testing.T) (w *worldtest.Harness, alice, bob *client, fx *emitter) {
	t.Helper()
	fx = &emitter{}
	w = newWorld(t, withEmitter(withContent(t, effectKinds), fx))
	alice, bob = claim(t, w)
	return w, alice, bob, fx
}

// dashParams are a dash hook's params.
type dashParams struct {
	Distance float64 `json:"distance"`
	Seconds  float64 `json:"seconds"`
}

// Ticks converts Seconds to ticks.
func (d dashParams) Ticks() uint64 {
	return uint64(math.Round(d.Seconds * float64(physics.ServerTickRateHz)))
}

// dash returns the kit slot of the dev champion's first dash, and its params.
func dash(t *testing.T) (int, dashParams) {
	t.Helper()
	abilities := tuningOf[ability.AbilityTuning](t).Abilities
	for slot, id := range kit(t) {
		if def := abilities[id]; def.Hook == "dash" {
			var d dashParams
			if err := json.Unmarshal(def.Params, &d); err != nil {
				t.Fatal(err)
			}
			return slot, d
		}
	}
	t.Fatal("the kit has no dash")
	return 0, dashParams{}
}

var (
	update = flag.Bool("update", false,
		"rewrite testdata from TestPredictionMatchesServer and TestViewFixture, and the maps from TestMapsAreBaked")
	recordTo = flag.String("record", "", "write TestPredictionMatchesServer's run to this file as JSON, for the wasm build")
	seed     = flag.Uint64("seed", 0, "TestRandomPlayIsPredicted's seed, to rerun a failure; 0 picks one")
)
