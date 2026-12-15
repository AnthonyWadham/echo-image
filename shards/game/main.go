// Command game is the gameplay shard: World runs it from shard.Modules at the build's tick rate.
package main

import (
	"fmt"

	"github.com/argus-labs/world-engine/world"
	"github.com/argus-labs/world-engine/world/server"
	"go.opentelemetry.io/otel"

	"echo_image/pkg/timestep"
	"echo_image/shards/game/content"
	"echo_image/shards/game/shard"
)

func main() {
	c, err := shard.LoadCatalog(content.FS)
	if err != nil {
		panic(err.Error())
	}
	world.Main(shard.Definition(c, otel.GetMeterProvider(), func(opts *server.Options) {
		rate, err := tickRate(opts.TickRate)
		if err != nil {
			panic(err.Error())
		}
		opts.TickRate, opts.Stages, opts.Interest = rate, shard.Stages, shard.Interest
	}))
}

// tickRate is the rate the shard runs at: this build's, which its sim and every client predictor
// step at. set, world.toml's tick_rate as the World CLI passes it, must be unset (0) or the same.
func tickRate(set int) (int, error) {
	if set != 0 && set != timestep.Rate {
		return 0, fmt.Errorf("world.toml's tick_rate is %d, but this shard is built for %d Hz: unset it", set,
			timestep.Rate)
	}
	return timestep.Rate, nil
}
