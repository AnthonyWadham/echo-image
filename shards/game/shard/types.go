package shard

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/ability"
	abilitycomp "echo_image/shards/game/internal/ability/component"
	areacomp "echo_image/shards/game/internal/area/component"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/echo"
	echocomp "echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/player"
	playercomp "echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/projectile"
	projectilecomp "echo_image/shards/game/internal/projectile/component"
)

// The game's types, one module per feature, named after it. They live here, not in each feature, so
// `world gen` writes every codec into this package, where Definition gives them all to the server.

// playerTypes declares the player feature's components, command, signal and event.
func playerTypes() world.ModuleDef {
	return world.Module("player",
		world.Component[playercomp.Player](),
		world.Component[playercomp.Champion](),
		world.Component[playercomp.InputQueue](),
		world.Component[playercomp.MoveSpeed](),
		world.Command[player.Input](),
		world.Signal[playercomp.BodyClaimed](),
		world.Event[player.BodySync](world.To(func(s player.BodySync) world.Identity { return s.To })),
	)
}

// echoTypes declares the echo feature's components and its sync event, sent to one player.
func echoTypes() world.ModuleDef {
	return world.Module("echo",
		world.Component[echocomp.Echo](),
		world.Component[echocomp.PathHistory](),
		world.Event[echo.EchoSync](world.To(func(s echo.EchoSync) world.Identity { return s.To })),
	)
}

// abilityTypes declares the ability feature's component, AbilityCast, and its sync event, sent to one
// player.
func abilityTypes() world.ModuleDef {
	return world.Module("ability",
		world.Component[abilitycomp.Abilities](),
		world.Signal[abilitycomp.AbilityCast](),
		world.Event[ability.AbilitySync](world.To(func(s ability.AbilitySync) world.Identity { return s.To })),
	)
}

// projectileTypes declares the projectile feature's component, the queue LaunchSystem drains,
// ShotEnded, and its sync event, sent to one player.
func projectileTypes() world.ModuleDef {
	return world.Module("projectile",
		world.Component[projectilecomp.Projectile](),
		world.Queue[projectilecomp.LaunchIntent](),
		world.Signal[projectilecomp.ShotEnded](),
		world.Event[projectile.ProjectileSync](world.To(func(s projectile.ProjectileSync) world.Identity {
			return s.To
		})),
	)
}

// combatTypes declares the combat feature's components, the queues DamageResolveSystem drains, Died
// and Downed.
func combatTypes() world.ModuleDef {
	return world.Module("combat",
		world.Component[combatcomp.Health](),
		world.Component[combatcomp.Downable](),
		world.Queue[combatcomp.DamageIntent](),
		world.Queue[combatcomp.HealIntent](),
		world.Signal[combatcomp.Died](),
		world.Signal[combatcomp.Downed](),
	)
}

// effectTypes declares the effect feature's component and the queue ResolveSystem drains.
func effectTypes() world.ModuleDef {
	return world.Module("effect",
		world.Component[effectcomp.Effects](),
		world.Queue[effectcomp.EffectIntent](),
	)
}

// areaTypes declares the area feature's component.
func areaTypes() world.ModuleDef {
	return world.Module("area", world.Component[areacomp.Area]())
}
