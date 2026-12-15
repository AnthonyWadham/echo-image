package ability

import (
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/ability/component"
	"echo_image/shards/game/internal/ability/hooks"
	effectcomp "echo_image/shards/game/internal/effect/component"
	playercomp "echo_image/shards/game/internal/player/component"
)

// CastSystem (move, after player.InputSystem and before player.MovementSystem) casts what each Body's
// frame this tick asks for, by cast.Gate, the gate the client predictor runs too: it starts each
// cast's cooldown and sends AbilityCast, and does nothing else. A caster is a Body with input, a
// champion, cooldowns and effects. It is the only writer of cooldowns. O(B·S) for B Bodies with S
// slots.
type CastSystem struct {
	Tuning    AbilityTuning
	Queues    world.Read[playercomp.InputQueue]
	Champions world.Read[playercomp.Champion]
	Effects   world.Read[effectcomp.Effects]
	Abilities world.Write[component.Abilities]
	Casts     world.Send[component.AbilityCast]
}

func (s CastSystem) Run(t world.Tick) {
	tuning := s.Tuning
	tick := uint64(t.Number)
	for body, q := range s.Queues.All() {
		f, ok := q.Queue().Applied(tick)
		if !ok || f.Buttons == 0 {
			continue
		}
		champion, hasChampion := s.Champions.Get(body)
		kit, hasKit := s.Abilities.Get(body)
		fx, hasEffects := s.Effects.Get(body)
		if !hasChampion || !hasKit || !hasEffects {
			continue
		}
		aimX, aimY := f.Aim()
		cooldowns, casts := tuning.Gate(champion.ID, slices.Collect(kit.Cooldowns.Values()),
			fx.Status(tick).Tags, f.Buttons, hooks.Vec2{X: aimX, Y: aimY}, tick)
		if len(casts) == 0 {
			continue
		}
		s.Abilities.Set(body, component.Abilities{Cooldowns: world.ListOf(cooldowns...)})
		for _, id := range casts {
			cause := component.Cause{Caster: body, Ability: id, Tick: tick, Seq: f.Seq}
			s.Casts.Send(component.AbilityCast{Cause: cause, AimX: aimX, AimY: aimY})
		}
	}
}
