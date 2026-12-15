package main

import (
	"strconv"
	"testing"

	"echo_image/pkg/timestep"
)

func TestTickRateMustBeUnsetOrTheBuilds(t *testing.T) {
	for env, ok := range map[string]bool{
		"": true, "0": true, strconv.Itoa(timestep.Rate): true,
		strconv.Itoa(timestep.Rate + 1): false, "-20": false, "20.5": false, "fast": false,
	} {
		if err := checkTickRate(env); (err == nil) != ok {
			t.Errorf("tick_rate %q: got %v, want ok %v", env, err, ok)
		}
	}
}
