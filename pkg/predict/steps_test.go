package predict_test

import (
	"testing"

	"echo_image/pkg/predict"
)

// A frame's step is compared once, the steps before it go with it, and a blind step after it means the
// server's state can't confirm the frames since.
func TestSteppedForgetsUpToTheFrameAndRefusesAfterABlindStep(t *testing.T) {
	var s predict.Steps[string]

	s.Add(1, "a", false)
	s.Add(2, "b", false)

	if was, ok := s.Stepped(1); !ok || was != "a" {
		t.Fatalf("frame 1 stepped %q (%v), want a", was, ok)
	}

	if _, ok := s.Stepped(1); ok {
		t.Fatal("frame 1 is compared twice")
	}

	s.Add(3, "c", true)
	s.Add(4, "d", false)

	if _, ok := s.Stepped(2); ok {
		t.Fatal("frame 2 is agreed with though frame 3, after it, was blind")
	}

	if was, ok := s.Stepped(3); !ok || was != "c" {
		t.Fatalf("frame 3 stepped %q (%v), want c: its own blindness is the server's to settle", was, ok)
	}

	s.Add(5, "e", false)
	s.Reset()

	if _, ok := s.Stepped(5); ok {
		t.Fatal("a step survives Reset")
	}
}
