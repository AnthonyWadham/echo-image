package levelstate

import "github.com/argus-labs/world-engine/world"

// ReconcileSystem makes Current name a live map of this build. It takes a requested change, then the
// build's file for that map, raising the epoch if either is new.
type ReconcileSystem struct {
	Maps    *Maps
	Current world.WriteSingleton[Current]
}

// Run panics if state names a map the build lacks: the snapshot came from another build, and a world purge
// starts over. State is empty at Init, so that only happens in a tick, where a purge can clear it.
func (s ReconcileSystem) Run(world.Tick) {
	was := s.Current.Get()
	now := was
	if now.Next != "" {
		now.ID, now.Next = now.Next, ""
	}
	if now.ID == "" {
		now.ID = s.Maps.defaultID
	}
	if live := s.Maps.live(now.ID); now.ID != was.ID || now.Hash != live.hash {
		now.Hash = live.hash
		now.Epoch++
	}
	if now != was {
		s.Current.Set(now)
	}
}
