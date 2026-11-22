// Package predict is the client half of prediction. Steps keeps each frame's predicted state, so a
// client can tell whether the server's state agrees once the server applies the frame. Version names the
// build of a sim, so a client predicts only with a predictor built from the server's own source. It
// imports no Cardinal, so a predictor built for the browser can import it.
package predict
