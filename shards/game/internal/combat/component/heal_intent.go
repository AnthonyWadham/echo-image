package component

import (
	"github.com/argus-labs/world-engine/world"

	abilitycomp "echo_image/shards/game/internal/ability/component"
)

// HealIntent asks DamageResolveSystem to heal Target, never above its MaxHP.
type HealIntent struct {
	Target world.Entity
	Credit world.Entity      // the Body credited with it
	Cause  abilitycomp.Cause // the cast that healed, if any
	Amount float64
}
