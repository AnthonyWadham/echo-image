package past

import (
	"fmt"

	"echo_image/pkg/timestep"
)

// Tuning is lag compensation's content: JSONFile names its file in a game's content.
type Tuning struct {
	Window Window `json:"window"`
}

// Window is how far back the view an action is judged at may be: what an honest client's view lags,
// added up. One window drives the client's drawing, the rows kept and the clamp. An older view is
// judged at the oldest, so a slower link must aim a little ahead.
type Window struct {
	InterpolationSeconds float64 `json:"interpolation_seconds"` // how far behind the newest tick a client draws
	QueueSeconds         float64 `json:"queue_seconds"`         // how long its frames wait in the server's queue
	PingSeconds          float64 `json:"ping_seconds"`          // the round trip it favors
}

// Seconds is the whole window.
func (w Window) Seconds() float64 { return w.InterpolationSeconds + w.QueueSeconds + w.PingSeconds }

// Ticks converts the window to ticks.
func (w Window) Ticks() uint64 {
	return uint64(timestep.Ticks(w.Seconds())) //nolint:gosec // G115: Validate holds the window >= 0.
}

// KeptRows is how many ticks of rows a target keeps: the oldest view Clamp allows, Ticks back, is
// judged (Across) from the row Ticks back and newer.
func (w Window) KeptRows() uint64 { return w.Ticks() }

// Clamp is the view a client's predicted action is judged at on tick: its client's, held to those the
// kept rows draw (Across), Ticks back to tick - 2, and 1 at least. An older view is judged at the oldest,
// so a high ping must aim ahead but still hits; a newer one, or NaN, at the newest.
func (w Window) Clamp(view float64, tick uint64) float64 {
	newest := max(float64(tick)-2, 1)
	if !(view <= newest) {
		return newest
	}

	return max(view, float64(tick)-float64(w.Ticks()), 1)
}

// JSONFile is the path within a game's content [embed.FS].
func (Tuning) JSONFile() string { return "history/tuning.json" }

// Validate runs at load time; a returned error panics the boot — fail loud on bad content.
func (t Tuning) Validate() error {
	w := t.Window
	//nolint:gosec // G115: the first test holds every part >= 0 before Ticks converts the sum.
	if !(w.InterpolationSeconds >= 0 && w.QueueSeconds >= 0 && w.PingSeconds >= 0) ||
		w.Ticks() < uint64(timestep.Ticks(w.InterpolationSeconds+w.QueueSeconds))+1 {
		return fmt.Errorf("history_tuning: window needs every part >= 0, and "+
			"ping_seconds of at least a tick at %d Hz, got %+v", timestep.Rate, w)
	}

	return nil
}
