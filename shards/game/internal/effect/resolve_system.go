package effect

import (
	"log/slog"
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/effect/status"
)

// ResolveSystem (act, last: after every EffectIntent sender) is the only writer of Effects. It drains
// its queue in a fixed order (the rules' Compare) and adds what it drained, so it applies from the next
// tick, and drops the entries that are over by then. So every system in a tick reads the same status.
// The rules are effect/status's, which the client predictor runs too. O(I log I + H·L) for I intents and
// H holders of L entries.
type ResolveSystem struct {
	Tuning EffectTuning

	Intents world.Drain[component.EffectIntent]
	Effects world.Write[component.Effects]
	Log     world.Log
}

func (s ResolveSystem) Run(t world.Tick) {
	tuning := s.Tuning
	next := uint64(t.Number) + 1
	intents := slices.SortedFunc(s.Intents.All(), func(a, b component.EffectIntent) int {
		return tuning.Compare(status.Intent(a), status.Intent(b))
	})
	for i := 0; i < len(intents); {
		j := i + 1
		for j < len(intents) && intents[j].Target == intents[i].Target {
			j++
		}
		if e := world.Entity(intents[i].Target); s.Effects.Has(e) {
			s.add(e, intents[i:j], next)
		}
		i = j
	}
	for e, fx := range s.Effects.All() {
		if fx.List.ContainsFunc(func(x status.Entry) bool { return x.Over(next) }) {
			fx.List = world.ListOf(status.Sweep(slices.Collect(fx.List.Values()), next)...)
			s.Effects.Set(e, fx)
		}
	}
}

// add adds intents, all for e, to e's effect list from tick on. An intent of an unknown kind is dropped
// with an error, since it's its sender's bug.
func (s ResolveSystem) add(e world.Entity, intents []component.EffectIntent, tick uint64) {
	fx, _ := s.Effects.Get(e)
	list := slices.Collect(fx.List.Values())
	for _, in := range intents {
		var ok bool
		if list, ok = s.Tuning.Apply(list, &fx.Next, status.Intent(in), tick); !ok {
			s.Log.Error("dropped an effect of unknown kind", slog.String("kind", in.Kind),
				slog.Uint64("target", in.Target))
		}
	}
	fx.List = world.ListOf(list...)
	s.Effects.Set(e, fx)
}
