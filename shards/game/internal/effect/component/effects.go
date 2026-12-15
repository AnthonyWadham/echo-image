// Package component holds the effect feature's ECS data: the effect list and EffectIntent. Any feature
// reads an entity's status here, and asks for a change by sending EffectIntent to effect's queue. It
// imports only the engine, the pure effect/status core and interact.
package component

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/effect/status"
	"echo_image/shards/game/internal/interact"
)

// TagsOf is the tags e's effects give it at tick, or none if it has no Effects.
func TagsOf(effects world.Read[Effects], e world.Entity, tick uint64) interact.Tags {
	fx, ok := effects.Get(e)
	if !ok {
		return 0
	}
	return fx.Status(tick).Tags
}

// Effects is an entity's timed effects, in the order they were added. Only effect.ResolveSystem
// writes it. Next numbers the entries.
type Effects struct {
	Next uint32
	List world.List[status.Entry]
}

// Status folds the entries active at tick.
func (e Effects) Status(tick uint64) status.Status { return status.Fold(e.List.Values(), tick) }

// Shown is the kinds active at tick, as other screens see them.
func (e Effects) Shown(tick uint64) world.List[status.Shown] {
	return world.ListOf(status.ShownAt(e.List.Values(), tick)...)
}
