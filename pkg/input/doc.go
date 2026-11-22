// Package input is a client's input stream on the server, for client-side prediction. Each entity a
// client plays has a Queue of its frames, which applies one frame a tick in sequence order, so the
// entity moves as its client predicted it when frames arrive late or bunched. The queue paces its client
// by a target depth that rises each time it runs dry, and keeps the client's view for lag compensation.
// The game owns its frame type (Frame), the command that carries frames, and which entity each client
// plays.
package input
