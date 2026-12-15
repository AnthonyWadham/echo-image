package area

import (
	"log/slog"

	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	interactplugin "echo_image/pkg/interact"
	"echo_image/pkg/team"
	"echo_image/shards/game/internal/area/component"
	combatcomp "echo_image/shards/game/internal/combat/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/physics"
)

// AreaSystem (act, after echo.ReplaySystem so each area is where its holder is this tick, and before
// combat.DamageResolveSystem) runs every area that has started. An area's holder has a pose and shape,
// and the side it acts for; a neutral holder (a map pickup) comes with its first user. One Box2D
// overlap finds the things touching its holder's first shape, and for each the first rule that matches
// decides what happens. It tests who is inside every tick and never trusts contact events.
// O(A·(log N + k)) for A areas with k things inside.
type AreaSystem struct {
	Tuning  AreaTuning
	Areas   world.Write[component.Area]
	Physics physics2d.Query
	Sides   team.Sides
	Effects world.Read[effectcomp.Effects]
	Damage  world.Push[combatcomp.DamageIntent]
	Log     world.Log
}

func (s AreaSystem) Run(t world.Tick) {
	tuning := s.Tuning
	tick := uint64(t.Number)
	var unknown []world.Entity
	for e, a := range s.Areas.All() {
		if tick < a.Start || !s.Sides.Teams.Has(e) || !s.Sides.Owners.Has(e) || !s.Physics.Transforms.Has(e) ||
			!s.Physics.Bodies.Has(e) {
			continue
		}
		def, ok := tuning.Kinds[a.Kind]
		if !ok {
			unknown = append(unknown, e)
			continue
		}
		s.act(e, def, tick)
	}
	// Removed after the search, since it changes the table being walked.
	for _, e := range unknown {
		a, _ := s.Areas.Get(e)
		s.Log.Error("removed an area of unknown kind", slog.String("kind", a.Kind))
		s.Areas.Delete(e)
	}
}

// act runs area e's rules on each thing that overlaps its first shape, a circle: the shapes its box
// finds, each tested exactly as Box2D's overlap does.
func (s AreaSystem) act(e world.Entity, def KindDef, tick uint64) {
	body, _ := s.Physics.Bodies.Get(e)
	pose, _ := s.Physics.Transforms.Get(e)
	shape := body.Shapes.At(0)
	center := physics.WorldPoint(pose, shape.LocalOffset)
	side := s.Sides.Of(e)
	r := shape.Radius
	hits := s.Physics.OverlapAABB(physics2d.AABBOverlapRequest{
		Min:    physics2d.Vec2{X: center.X - r, Y: center.Y - r},
		Max:    physics2d.Vec2{X: center.X + r, Y: center.Y + r},
		Filter: &physics2d.QueryFilter{CategoryBits: uint64(interact.Area), MaskBits: uint64(def.meets())},
	})
	for _, hit := range hits {
		if hit.Entity == e {
			continue
		}
		thingBody, _ := s.Physics.Bodies.Get(hit.Entity)
		thingPose, _ := s.Physics.Transforms.Get(hit.Entity)
		thingShape := thingBody.Shapes.At(hit.Shape)
		if !physics.CircleTouches(center, shape.Radius, thingPose, thingShape) {
			continue
		}
		kind := interact.Kind(thingShape.CategoryBits)
		tags := effectcomp.TagsOf(s.Effects, hit.Entity, tick)
		if rule, _, ok := interactplugin.First(def.Rules, kind, s.relation(side, hit.Entity), tags); ok {
			// Self is the only To so far.
			s.Damage.Push(combatcomp.DamageIntent{
				Target: e, Credit: world.Entity(side.Owner), Amount: rule.DamagePerSecond * physics.SecondsPerTick,
				Until: 1,
			})
		}
	}
}

// relation returns how thing relates to side. A thing that acts for no player is neutral.
func (s AreaSystem) relation(side interactplugin.Side, thing world.Entity) interactplugin.Relation {
	if !s.Sides.Owners.Has(thing) || !s.Sides.Teams.Has(thing) {
		return interactplugin.Neutral
	}
	return side.Relation(s.Sides.Of(thing))
}
