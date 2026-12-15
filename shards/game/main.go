package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/timestep"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/shard"
)

func main() {
	if err := checkTickRate(os.Getenv("CARDINAL_TICK_RATE")); err != nil {
		panic(err.Error())
	}
	world, err := cardinal.NewWorld(cardinal.WorldOptions{
		TickRate:     physics.ServerTickRateHz,
		SnapshotRate: uint32(timestep.Ticks(0.5)), // ticks between snapshots: half a second at any rate
	})
	if err != nil {
		panic(err.Error())
	}
	shard.Register(world)
	world.StartGame()
}

// checkTickRate fails unless env, world.toml's tick_rate as the World CLI passes it, is unset or this
// build's rate. Cardinal would run at it in place of WorldOptions.TickRate, but the build tag sets the
// rate the sim and every client predictor step at.
func checkTickRate(env string) error {
	if env == "" {
		return nil
	}
	n, err := strconv.ParseUint(env, 10, 32)
	if err != nil || (n != 0 && n != timestep.Rate) {
		return fmt.Errorf("world.toml's tick_rate is %q, but this shard is built for %d Hz: unset it", env,
			timestep.Rate)
	}
	return nil
}
