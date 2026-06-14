package pet

import (
	"math/rand"
	"time"
)

const (
	BehaviorIdle  = "idle"
	BehaviorWalk  = "walk"
	BehaviorDrag  = "drag"
	BehaviorFall  = "fall"
	BehaviorSleep = "sleep"
	BehaviorSick  = "sick"
	BehaviorEat   = "eat"
	BehaviorChase = "chase"
	BehaviorDead  = "dead"
)

type Behavior struct {
	Current    string
	Facing     int
	since      time.Time
	nextSwitch time.Time
	rng        *rand.Rand
}

func NewBehavior(seed int64) *Behavior {
	return &Behavior{
		Current:    BehaviorIdle,
		Facing:     1,
		since:      time.Now(),
		nextSwitch: time.Now().Add(2 * time.Second),
		rng:        rand.New(rand.NewSource(seed)),
	}
}

func (b *Behavior) Update(s *Stats, dragging bool, userIdle bool, hour int, p Personality) bool {
	now := time.Now()

	if dragging {
		return b.set(BehaviorDrag)
	}

	if s.Health < 30 {
		return b.set(BehaviorSick)
	}

	if userIdle && (hour >= 23 || hour < 6) && p.Energy < 0.7 {
		return b.set(BehaviorSleep)
	}
	if s.Energy < 15 {
		return b.set(BehaviorSleep)
	}

	if userIdle && p.Energy > 0.6 && b.rng.Float64() < 0.3 {
		return b.set(BehaviorChase)
	}

	if now.After(b.nextSwitch) {
		b.scheduleNext()
		walkProb := 0.3 + 0.4*p.Energy
		if b.rng.Float64() < walkProb {
			b.Facing = pickFacing(b.rng)
			return b.set(BehaviorWalk)
		}
		return b.set(BehaviorIdle)
	}
	return false
}

func (b *Behavior) set(state string) bool {
	if b.Current == state {
		return false
	}
	b.Current = state
	b.since = time.Now()
	return true
}

func (b *Behavior) scheduleNext() {
	dur := time.Duration(2000+b.rng.Intn(4000)) * time.Millisecond
	b.nextSwitch = time.Now().Add(dur)
}

func pickFacing(rng *rand.Rand) int {
	if rng.Float64() < 0.5 {
		return -1
	}
	return 1
}

func ReactionDelay(rng *rand.Rand) time.Duration {
	return time.Duration(200+rng.Intn(400)) * time.Millisecond
}

type ProactiveLimiter struct {
	maxPerDay int
	today     []time.Time
}

func NewProactiveLimiter(maxPerDay int) *ProactiveLimiter {
	return &ProactiveLimiter{maxPerDay: maxPerDay}
}

func (l *ProactiveLimiter) Allow() bool {
	now := time.Now()
	cutoff := now.Add(-24 * time.Hour)
	kept := l.today[:0]
	for _, t := range l.today {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.today = kept
	if len(l.today) >= l.maxPerDay {
		return false
	}
	l.today = append(l.today, now)
	return true
}
