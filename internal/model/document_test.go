package model

import (
	"testing"
	"time"
)

// goldenPin is the as_of the golden fixtures hardcode. The live clock must never
// coincidentally equal it; the determinism tests pin a clock precisely because
// the live path does not.
const goldenPin = "2026-06-25T07:17:01-07:00"

// TestStampLiveClock proves the live path stamps real, recent time -- not a
// pinned constant. This converts "verified once" into "cannot regress."
func TestStampLiveClock(t *testing.T) {
	got := Stamp()

	ts, err := time.Parse(time.RFC3339, got)
	if err != nil {
		t.Fatalf("as_of %q is not RFC3339: %v", got, err)
	}
	if d := time.Since(ts); d < 0 || d > 5*time.Second {
		t.Fatalf("as_of %q is %v from now, not recent", got, d)
	}
	if got == goldenPin {
		t.Fatalf("live as_of equals the golden pin %q; clock is not live", goldenPin)
	}
}

// TestStampInjectable confirms the clock is pinnable, which is what lets the
// golden path hold as_of constant while the live path moves.
func TestStampInjectable(t *testing.T) {
	fixed := time.Date(2026, 6, 25, 7, 17, 1, 0, time.FixedZone("", -7*3600))
	orig := Clock
	Clock = func() time.Time { return fixed }
	defer func() { Clock = orig }()

	if got := Stamp(); got != goldenPin {
		t.Fatalf("pinned Stamp() = %q, want %q", got, goldenPin)
	}
}
