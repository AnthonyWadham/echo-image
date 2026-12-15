package main

import (
	"testing"

	"echo_image/pkg/timestep"
)

func TestTickRateMustBeUnsetOrTheBuilds(t *testing.T) {
	for set, ok := range map[int]bool{0: true, timestep.Rate: true, timestep.Rate + 1: false, -20: false} {
		if rate, err := tickRate(set); (err == nil) != ok || (ok && rate != timestep.Rate) {
			t.Errorf("tick_rate %d: got %d, %v, want ok %v", set, rate, err, ok)
		}
	}
}
