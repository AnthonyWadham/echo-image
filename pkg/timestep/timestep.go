// Package timestep is the fixed timestep that Cardinal ticks, the physics step and a client predictor
// all run at: 20 Hz, or 60 Hz built with -tags rate60. It imports only math, so a predictor builds it
// for wasm. Every duration becomes ticks through Ticks, and nowhere else.
package timestep

import "math"

// Seconds is one tick: 1 / Rate.
const Seconds = 1.0 / float64(Rate)

// Ticks is seconds as whole ticks at Rate.
func Ticks(seconds float64) int { return int(math.Round(seconds * float64(Rate))) }
