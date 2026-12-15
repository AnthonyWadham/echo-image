package history

import (
	"github.com/argus-labs/world-engine/world"

	historyplugin "echo_image/pkg/history"
	"echo_image/shards/game/internal/viewer"
)

// TargetSyncSystem (publish, after RecordSystem) sends each player the rows of the Bodies and Echoes
// they may see, as history.TargetSync.
type TargetSyncSystem struct {
	Targets historyplugin.Targets
	Viewers viewer.Viewers
}

func (s TargetSyncSystem) Run(t world.Tick) {
	s.Targets.Sync(uint64(t.Number), s.Viewers.All())
}
