package ability

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/netsync"
	"echo_image/shards/game/internal/ability/component"
	playercomp "echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/viewer"
)

// AbilitySyncSystem (publish) sends each player their team's kits, as AbilitySync: each Body's with a
// champion, cooldowns and a team. O(B·S) to collect, then one event per player.
type AbilitySyncSystem struct {
	Tuning    AbilityTuning
	Viewers   viewer.Viewers
	Champions world.Read[playercomp.Champion]
	Abilities world.Read[component.Abilities]
	Syncs     world.Emit[AbilitySync]
}

func (s AbilitySyncSystem) Run(t world.Tick) {
	viewers := s.Viewers.All()
	if len(viewers) == 0 {
		return
	}
	kits := s.Tuning.Kits
	abilities := netsync.Items[AbilityState]{Teams: s.Viewers.Teams}
	for e, state := range s.Abilities.All() {
		champion, ok := s.Champions.Get(e)
		if !ok || !s.Viewers.Teams.Has(e) {
			continue
		}
		for i, id := range kits[champion.ID] {
			abilities.Add(e, netsync.Allies, AbilityState{
				Body:      uint64(e),
				Slot:      uint32(i),
				Ability:   id,
				ReadyTick: state.ReadyTick(id),
			})
		}
	}
	lists := abilities.Lists(viewers)
	for _, v := range viewers {
		s.Syncs.Send(AbilitySync{To: v.Player, Tick: uint64(t.Number), Abilities: lists.For(v)})
	}
}
