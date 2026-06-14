package pet

import (
	"testing"
	"time"
)

func TestNewBehavior(t *testing.T) {
	b := NewBehavior(42)
	if b.Current != BehaviorIdle {
		t.Errorf("NewBehavior Current = %q, want %q", b.Current, BehaviorIdle)
	}
	if b.Facing != 1 {
		t.Errorf("NewBehavior Facing = %d, want 1", b.Facing)
	}
}

func defaultStats() *Stats {
	return &Stats{
		Hunger:    80,
		Mood:      80,
		Cleanline: 80,
		Health:    80,
		Energy:    80,
		Intimacy:  50,
		AgeDays:   1,
		PoopCount: 0,
		Alive:     true,
	}
}

func defaultPersonality() Personality {
	return Personality{
		Kindness:  0.5,
		Stability: 0.5,
		Sincerity: 0.5,
		Loyalty:   0.5,
		Empathy:   0.5,
		Energy:    0.5,
		Gluttony:  0.5,
	}
}

func TestUpdateReturnsFalseWhenUnchanged(t *testing.T) {
	b := NewBehavior(1)
	s := defaultStats()
	p := defaultPersonality()

	// First call may or may not change state depending on nextSwitch timing.
	// Force the behavior to idle and ensure nextSwitch is in the future so
	// the normal-path timer branch does not fire.
	b.Current = BehaviorIdle
	b.nextSwitch = time.Now().Add(10 * time.Second)

	// With no special conditions and nextSwitch far away, Update should
	// return false (no state change).
	changed := b.Update(s, false, false, 12, p)
	if changed {
		t.Errorf("Update returned true when no state change expected; Current=%q", b.Current)
	}
}

func TestUpdateReturnsTrueOnStateChange(t *testing.T) {
	b := NewBehavior(1)
	s := defaultStats()
	p := defaultPersonality()

	// Start at idle, then trigger drag which should change state.
	b.Current = BehaviorIdle
	changed := b.Update(s, true, false, 12, p)
	if !changed {
		t.Error("Update returned false when dragging should switch to drag")
	}
	if b.Current != BehaviorDrag {
		t.Errorf("Current = %q, want %q", b.Current, BehaviorDrag)
	}

	// Calling again while still dragging should return false (already drag).
	changed = b.Update(s, true, false, 12, p)
	if changed {
		t.Error("Update returned true when already in drag state")
	}
}

func TestDraggingSwitchesToDrag(t *testing.T) {
	b := NewBehavior(99)
	s := defaultStats()
	p := defaultPersonality()

	b.Current = BehaviorWalk
	b.Update(s, true, false, 12, p)
	if b.Current != BehaviorDrag {
		t.Errorf("Current = %q, want %q", b.Current, BehaviorDrag)
	}
}

func TestLowHealthSwitchesToSick(t *testing.T) {
	b := NewBehavior(7)
	s := defaultStats()
	s.Health = 20 // below 30
	p := defaultPersonality()

	b.Current = BehaviorIdle
	changed := b.Update(s, false, false, 12, p)
	if !changed {
		t.Error("Update returned false when health < 30 should switch to sick")
	}
	if b.Current != BehaviorSick {
		t.Errorf("Current = %q, want %q", b.Current, BehaviorSick)
	}
}

func TestLowEnergySwitchesToSleep(t *testing.T) {
	b := NewBehavior(7)
	s := defaultStats()
	s.Energy = 10 // below 15
	p := defaultPersonality()

	b.Current = BehaviorIdle
	changed := b.Update(s, false, false, 12, p)
	if !changed {
		t.Error("Update returned false when energy < 15 should switch to sleep")
	}
	if b.Current != BehaviorSleep {
		t.Errorf("Current = %q, want %q", b.Current, BehaviorSleep)
	}
}

func TestDragTakesPriorityOverSick(t *testing.T) {
	b := NewBehavior(7)
	s := defaultStats()
	s.Health = 10 // sick condition met
	p := defaultPersonality()

	b.Current = BehaviorIdle
	b.Update(s, true, false, 12, p) // dragging=true
	if b.Current != BehaviorDrag {
		t.Errorf("drag should take priority over sick; Current = %q", b.Current)
	}
}

func TestSickTakesPriorityOverSleep(t *testing.T) {
	b := NewBehavior(7)
	s := defaultStats()
	s.Health = 20 // sick
	s.Energy = 5  // sleep
	p := defaultPersonality()

	b.Current = BehaviorIdle
	b.Update(s, false, false, 12, p)
	if b.Current != BehaviorSick {
		t.Errorf("sick should take priority over sleep; Current = %q", b.Current)
	}
}

func TestProactiveLimiterAllowsUpToMax(t *testing.T) {
	lim := NewProactiveLimiter(3)
	for i := 0; i < 3; i++ {
		if !lim.Allow() {
			t.Errorf("Allow() returned false on call %d, want true", i+1)
		}
	}
	if lim.Allow() {
		t.Error("Allow() returned true on 4th call, want false (limit=3)")
	}
	if lim.Allow() {
		t.Error("Allow() returned true on 5th call, want false")
	}
}

func TestProactiveLimiterExpiresOldEntries(t *testing.T) {
	lim := NewProactiveLimiter(3)

	// Manually insert entries that are >24h old.
	old := time.Now().Add(-25 * time.Hour)
	lim.today = []time.Time{old, old, old}

	// All three are expired, so Allow should return true.
	if !lim.Allow() {
		t.Error("Allow() returned false after all entries expired, want true")
	}
}

func TestProactiveLimiterPartialExpiry(t *testing.T) {
	lim := NewProactiveLimiter(3)

	old := time.Now().Add(-25 * time.Hour)
	recent := time.Now().Add(-1 * time.Hour)
	lim.today = []time.Time{old, recent, recent}

	// After pruning the old entry, 2 recent remain. Allow should succeed (2 < 3).
	if !lim.Allow() {
		t.Error("Allow() returned false with only 2 non-expired entries, want true")
	}
	// Now 3 entries. Next call should fail.
	if lim.Allow() {
		t.Error("Allow() returned true when at limit after partial expiry")
	}
}

func TestReactionDelayRange(t *testing.T) {
	rng := NewBehavior(123).rng
	for i := 0; i < 100; i++ {
		d := ReactionDelay(rng)
		if d < 200*time.Millisecond || d >= 600*time.Millisecond {
			t.Errorf("ReactionDelay = %v, want [200ms, 600ms)", d)
		}
	}
}
