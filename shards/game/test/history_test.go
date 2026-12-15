package test

import (
	"fmt"
	"testing"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/pkg/cardinal"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/history/past"
	interactplugin "echo_image/pkg/interact"
	"echo_image/pkg/ref"
	"echo_image/pkg/team"
	"echo_image/shards/game/internal/echo"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/history"
	"echo_image/shards/game/internal/interact"
)

// Each recorded thing is in each tick's target_sync, and only those. Its history keeps the rows every view
// the window allows is drawn from, one per tick in a ring of KeptRows, and its newest row is what the
// sync shows of it: what screens draw, and what predictors place it by, as the server's shots meet it.
// Each Body and Echo is predicted by its client; body_sync and echo_sync send only what rows lack.
func TestHistoryIsWhatSyncsShow(t *testing.T) {
	w, _, bob, fx := fxDuel(t)
	fx.effect(yourBody(t, bodiesFor(t, w, "bob")), effectcomp.EffectIntent{Kind: "stun", Ticks: 3})
	keep := int(tuningOf[history.HistoryTuning](t).Window.KeptRows())
	stunned := false
	check := func(what string, tr historyplugin.History, want past.Row, full bool) {
		t.Helper()
		rows := tr.AppendRows(nil, want.Tick+1)
		if tr.Rows.Len() != keep || len(rows) == 0 || full && len(rows) != keep || rows[len(rows)-1] != want {
			t.Fatalf("%s: %d slots, %d rows ending %v, want %d of each, ending %+v", what, tr.Rows.Len(), len(rows),
				rows[max(len(rows)-1, 0):], keep, want)
		}
		for i, r := range rows {
			if r.Tick != want.Tick-uint64(len(rows)-1-i) {
				t.Fatalf("%s: row %d is tick %d, want one row per tick up to %d", what, i, r.Tick, want.Tick)
			}
		}
	}
	predicted := func(what string, serial uint64) {
		t.Helper()
		r := rowOf(t, w, "alice", serial)
		if !w.Entity(cardinal.EntityID(r.EntityID)).Get[historyplugin.History]().Predicted {
			t.Fatalf("%s %d isn't predicted", what, r.EntityID)
		}
	}
	type hasHistory struct{ History historyplugin.History }
	for i := range keep + 4 {
		bob.move(0, 1) // stunned at first, then he walks
		w.Tick()
		bodies, echoes := bodiesFor(t, w, "alice"), sentTo[echo.EchoSync](t, w, "alice")
		targets := sentTo[historyplugin.TargetSync](t, w, "alice")
		sent := map[uint64]historyplugin.TargetState{}
		for s := range targets.Targets.Values() {
			sent[s.EntityID] = s
		}
		held := 0
		for e := range w.Contains[hasHistory]().Iter() {
			held++
			s, ok := sent[uint64(e.ID())]
			if !ok {
				t.Fatalf("tick %d: target_sync lacks recorded thing %d", targets.Tick, e.ID())
			}
			stunned = stunned || interact.Kind(s.Kind) == interact.Body && interact.Tags(s.Tags)&interact.Stunned != 0
			check(fmt.Sprintf("target %d", s.EntityID), e.Get[historyplugin.History](), past.Row{Tick: targets.Tick,
				Kind: s.Kind, Side: interactplugin.Side{Owner: s.Owner, Team: s.Team}, Center: box2d.Vec2{X: s.X, Y: s.Y},
				Radius: s.Radius, Tags: s.Tags, Until: s.Until}, i >= keep)
			if s.Serial != e.Get[ref.Spawn]().Serial || s.Owner != uint64(e.Get[team.Owner]().Entity) {
				t.Fatalf("target_sync sent %+v, want its serial and owner", s)
			}
		}
		if targets.Tick != bodies.Tick || targets.Targets.Len() != held {
			t.Fatalf("target_sync %+v, want tick %d's %d recorded things", targets, bodies.Tick, held)
		}
		for b := range bodies.Bodies.Values() { // what the rows lack, of each
			predicted("Body", b.Serial)
		}
		for e := range echoes.Echoes.Values() {
			predicted("Echo", e.Serial)
		}
	}
	if !stunned {
		t.Fatal("no sync showed bob stunned")
	}
}
