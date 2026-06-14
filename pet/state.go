package pet

import (
	"math"
	"pixelpet/locale"
	"time"
)

const (
	hungerDecayPerMin   = 100.0 / (24 * 60)
	moodDecayPerMin     = 100.0 / (20 * 60)
	cleanDecayPerMin    = 100.0 / (30 * 60)
	energyDecayPerMin   = 100.0 / (28 * 60)
	intimacyDecayPerDay = 3.0
	poopIntervalMinutes = 180.0
)

// Tick advances real-time state. dt is wall-clock time since last tick.
// Large dt is split into sub-steps to avoid integration errors in health pressure.
func (s *Stats) Tick(dt time.Duration, p Personality, f Faction) {
	if !s.Alive {
		return
	}
	const maxStep = 30 * time.Minute
	remaining := dt
	for remaining > 0 && s.Alive {
		step := remaining
		if step > maxStep {
			step = maxStep
		}
		s.tickStep(step, p, f)
		remaining -= step
	}
}

func (s *Stats) tickStep(dt time.Duration, p Personality, f Faction) {
	mins := dt.Minutes()

	s.Hunger -= hungerDecayPerMin * mins * (0.7 + 0.6*p.Gluttony)
	s.Energy -= energyDecayPerMin * mins * (0.7 + 0.6*p.Energy)
	s.Mood -= moodDecayPerMin * mins * (1.3 - 0.6*p.Stability)
	s.Cleanline -= cleanDecayPerMin * mins

	clampAll(s)

	newPoop := int(mins / poopIntervalMinutes)
	if newPoop > 0 {
		s.PoopCount += newPoop
		s.Cleanline -= float64(newPoop) * 8
		clampAll(s)
	}

	healthPressure := 0.0
	if s.Hunger < 15 {
		healthPressure += (15 - s.Hunger) * 0.025
	}
	if s.Cleanline < 15 {
		healthPressure += (15 - s.Cleanline) * 0.018
	}
	if s.Energy < 10 {
		healthPressure += (10 - s.Energy) * 0.012
	}
	if healthPressure > 0 {
		s.Health -= healthPressure * mins / 60
	} else if s.Hunger > 40 && s.Cleanline > 40 {
		s.Health += 2.0 * mins / 60
	}

	s.Intimacy -= intimacyDecayPerDay * (mins / (24 * 60))

	clampAll(s)

	if s.Health <= 0 {
		s.Health = 0
		s.Alive = false
	}
}

// SettleOffline catches up on elapsed real time since last seen.
// Returns a human-readable description of what happened while offline.
func (s *Stats) SettleOffline(lastSeen time.Time, now time.Time, p Personality, f Faction) string {
	gap := now.Sub(lastSeen)
	if gap < time.Minute {
		return ""
	}

	beforeHealth := s.Health
	beforePoop := s.PoopCount
	wasAlive := s.Alive

	s.AgeDays += int(gap.Hours() / 24)

	s.Tick(gap, p, f)

	hours := int(gap.Hours())
	switch {
	case wasAlive && !s.Alive:
		return locale.T("offline_too_late")
	case hours >= 48:
		return locale.T("offline_long_gone")
	case s.PoopCount > beforePoop+2:
		return locale.T("offline_poop")
	case beforeHealth-s.Health > 20:
		return locale.T("offline_unwell")
	case hours >= 8:
		return locale.T("offline_welcome_back")
	default:
		return ""
	}
}

func (f *Faction) ApplyTransition(dt time.Duration) {
	if f.Transition >= 1.0 {
		return
	}
	f.Transition += dt.Hours() / (3 * 24)
	if f.Transition > 1.0 {
		f.Transition = 1.0
	}
}

func (f *Faction) Switch(to string) {
	if f.Alignment == to {
		return
	}
	f.Alignment = to
	f.Transition = 0.0
	f.SwitchCount++
	if f.SwitchCount >= 6 {
		f.Alignment = FactionChaos
		f.Transition = 0.0
	}
}

func clampAll(s *Stats) {
	s.Hunger = clamp(s.Hunger)
	s.Mood = clamp(s.Mood)
	s.Cleanline = clamp(s.Cleanline)
	s.Health = clamp(s.Health)
	s.Energy = clamp(s.Energy)
	s.Intimacy = clamp(s.Intimacy)
	if s.PoopCount < 0 {
		s.PoopCount = 0
	}
}

func clamp(v float64) float64 {
	return math.Max(0, math.Min(100, v))
}

func (s *Stats) LifeStage() string {
	switch {
	case s.AgeDays < 1:
		return "egg"
	case s.AgeDays < 4:
		return "baby"
	case s.AgeDays < 14:
		return "child"
	default:
		return "adult"
	}
}
