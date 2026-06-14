package pet

import (
	"testing"
	"time"
)

func midPet() *SaveData {
	return &SaveData{
		Personality: Personality{
			Kindness: 0.5, Stability: 0.5, Sincerity: 0.5,
			Loyalty: 0.5, Empathy: 0.5, Energy: 0.5, Gluttony: 0.5,
		},
		Faction: Faction{Alignment: FactionAngel, Transition: 1.0},
		Stats: Stats{
			Hunger: 80, Mood: 80, Cleanline: 100, Health: 100,
			Energy: 90, Intimacy: 50, AgeDays: 5, Alive: true,
		},
	}
}

func TestCalibration_NormalCareKeepsPetAlive(t *testing.T) {
	s := midPet()
	for day := 0; day < 30; day++ {
		for feed := 0; feed < 3; feed++ {
			s.Stats.Tick(8*time.Hour, s.Personality, s.Faction)
			if !s.Stats.Alive {
				t.Fatalf("pet died on day %d — decay rate too harsh, calibrate state.go", day)
			}
			s.Stats.Hunger = 90
			s.Stats.Cleanline = 100
			s.Stats.PoopCount = 0
			s.Stats.Energy = 90
		}
	}
	if s.Stats.Health < 50 {
		t.Errorf("health only %.0f after 30 days of normal care, should stay above 50", s.Stats.Health)
	}
}

func TestCalibration_TwoDaysOfflineShouldNotKill(t *testing.T) {
	s := midPet()
	s.Stats.AgeDays = 20

	msg := s.Stats.SettleOffline(
		time.Now().Add(-48*time.Hour), time.Now(),
		s.Personality, s.Faction,
	)

	if !s.Stats.Alive {
		t.Errorf("pet died after 48h offline — too harsh for adult pet")
	}
	if msg == "" {
		t.Errorf("48h offline should produce a complaint message, got empty")
	}
	t.Logf("48h offline: hunger=%.0f health=%.0f, complaint: %q",
		s.Stats.Hunger, s.Stats.Health, msg)
}

func TestNeglect_LongTermShouldKill(t *testing.T) {
	s := midPet()
	s.Stats.Tick(10*24*time.Hour, s.Personality, s.Faction)
	if s.Stats.Alive {
		t.Errorf("pet survived 10 days of total neglect — death mechanic is broken")
	}
}

func TestDrift_IsSlow(t *testing.T) {
	p := Personality{Kindness: 0.5}
	before := p.Kindness
	p.DriftFromCare(ActionComfort, Faction{Alignment: FactionAngel})
	delta := p.Kindness - before
	if delta > 0.02 {
		t.Errorf("single comfort shifted kindness by %.4f, too fast — personality should drift slowly", delta)
	}
	if delta <= 0 {
		t.Errorf("comfort should slightly increase kindness, got %.4f", delta)
	}
}

func TestFaction_SwitchHasTransition(t *testing.T) {
	f := Faction{Alignment: FactionAngel, Transition: 1.0}
	f.Switch(FactionDemon)
	if f.Transition != 0.0 {
		t.Errorf("transition should reset to 0 after switch, got %.2f", f.Transition)
	}
	f.ApplyTransition(24 * time.Hour)
	if f.Transition >= 1.0 {
		t.Errorf("transition completed in 1 day, should take ~3 days")
	}
}

func TestFaction_ChaosUnlock(t *testing.T) {
	f := Faction{Alignment: FactionAngel, Transition: 1.0}
	for i := 0; i < 6; i++ {
		if i%2 == 0 {
			f.Switch(FactionDemon)
		} else {
			f.Switch(FactionAngel)
		}
	}
	if f.Alignment != FactionChaos {
		t.Errorf("6 faction switches should unlock chaos, got %s", f.Alignment)
	}
}
