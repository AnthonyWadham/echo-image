package echo

import (
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/team"
	"echo_image/shards/game/internal/echo/component"
	playercomp "echo_image/shards/game/internal/player/component"
)

// ReplaySystem (move, after player.MovementSystem so the Body pose is current, before the physics
// step) samples each Body's pose into its Echo's ring buffer and moves the Echo to the pose from
// delayTicks ago: the delayed replay. Each Echo's ring is sized to its champion's delay at spawn. The
// Echo is BodyTypeManual, so the reconcile before this tick's step moves its Box2D body there.
//
// It is the only writer of PathHistory.
type ReplaySystem struct {
	Echoes     world.Read[component.Echo]
	Owners     world.Read[team.Owner]
	Players    world.Read[playercomp.Player] // an owner must be a Body; never read
	Paths      world.Write[component.PathHistory]
	Transforms world.Write[physics2d.Transform2D]
}

func (s ReplaySystem) Run(world.Tick) {
	for e := range s.Echoes.All() {
		owner, ok := s.Owners.Get(e)
		if !ok || !s.Players.Has(owner.Entity) {
			continue // owner Body gone
		}
		body, hasBody := s.Transforms.Get(owner.Entity)
		h, hasPath := s.Paths.Get(e)
		pose, hasPose := s.Transforms.Get(e)
		if !hasBody || !hasPath || !hasPose {
			continue
		}

		n := h.Poses.Len() // >= 2: EchoTuning.Validate forces each delay >= 1 tick and spawn sizes the ring to delay+1
		// Record the Body's current pose as the newest frame, then read the oldest slot — the pose from
		// delayTicks ago, since the ring is delayTicks+1 long — and drive the Echo there.
		h.Head = (h.Head + 1) % n
		h.Poses.Set(h.Head, body.Position)
		pose.Position = h.Poses.At((h.Head + 1) % n) // the oldest
		s.Transforms.Set(e, pose)
		s.Paths.Set(e, h)
	}
}
