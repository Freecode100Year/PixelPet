package pet

import "testing"

// newTestSave returns a healthy pet with mid-range personality and sensible stat defaults.
func newTestSave() *SaveData {
	return &SaveData{
		Personality: Personality{
			Kindness: 0.5, Stability: 0.5, Sincerity: 0.5,
			Loyalty: 0.5, Empathy: 0.5, Energy: 0.5, Gluttony: 0.5,
		},
		Faction: Faction{Alignment: FactionAngel, Transition: 1.0},
		Stats: Stats{
			Hunger: 50, Mood: 50, Cleanline: 50, Health: 50,
			Energy: 50, Intimacy: 30, AgeDays: 5, PoopCount: 2,
			Alive: true,
		},
	}
}

// --- Dispatch ---

func TestInteract_DispatchesCorrectly(t *testing.T) {
	actions := []struct {
		action   string
		reaction string
	}{
		{ActionFeed, "happy"},
		{ActionPlay, "playful"},
		{ActionClean, "relieved"},
		{ActionSleep, "sleepy"},
		{ActionHeal, "grateful"},
		{ActionComfort, "warmed"},
	}
	for _, tc := range actions {
		s := newTestSave()
		res := s.Interact(tc.action, "")
		if !res.Accepted {
			t.Errorf("action %q should be accepted", tc.action)
		}
		if res.Reaction != tc.reaction {
			t.Errorf("action %q: expected reaction %q, got %q", tc.action, tc.reaction, res.Reaction)
		}
	}
}

func TestInteract_UnknownAction(t *testing.T) {
	s := newTestSave()
	res := s.Interact("dance", "")
	if res.Accepted {
		t.Error("unknown action should not be accepted")
	}
	if res.Reaction != "confused" {
		t.Errorf("expected reaction 'confused', got %q", res.Reaction)
	}
}

// --- Feed ---

func TestFeed_MeatGives30(t *testing.T) {
	s := newTestSave()
	before := s.Stats.Hunger
	s.Interact(ActionFeed, "meat")
	if got := s.Stats.Hunger - before; got < 29.9 || got > 30.1 {
		t.Errorf("meat should add 30 hunger, got %.1f", got)
	}
}

func TestFeed_VeggieGives20(t *testing.T) {
	s := newTestSave()
	s.Stats.Hunger = 30
	before := s.Stats.Hunger
	s.Interact(ActionFeed, "veggie")
	if got := s.Stats.Hunger - before; got < 19.9 || got > 20.1 {
		t.Errorf("veggie should add 20 hunger, got %.1f", got)
	}
}

func TestFeed_SweetGives15(t *testing.T) {
	s := newTestSave()
	s.Stats.Hunger = 30
	before := s.Stats.Hunger
	s.Interact(ActionFeed, "sweet")
	if got := s.Stats.Hunger - before; got < 14.9 || got > 15.1 {
		t.Errorf("sweet should add 15 hunger, got %.1f", got)
	}
}

func TestFeed_PickyEaterRefusesVeggie(t *testing.T) {
	s := newTestSave()
	s.Quirks = []Quirk{{ID: "picky_eater", Name: "Picky Eater"}}
	s.Personality.Gluttony = 0.3 // below 0.5 threshold
	res := s.Interact(ActionFeed, "veggie")
	if res.Accepted {
		t.Error("picky eater with low gluttony should refuse veggie")
	}
	if res.Reaction != "refuse" {
		t.Errorf("expected reaction 'refuse', got %q", res.Reaction)
	}
}

func TestFeed_PickyEaterAcceptsVeggieWithHighGluttony(t *testing.T) {
	s := newTestSave()
	s.Quirks = []Quirk{{ID: "picky_eater", Name: "Picky Eater"}}
	s.Personality.Gluttony = 0.7 // above 0.5 threshold
	res := s.Interact(ActionFeed, "veggie")
	if !res.Accepted {
		t.Error("picky eater with high gluttony should still accept veggie")
	}
}

func TestFeed_TooFullRefused(t *testing.T) {
	s := newTestSave()
	s.Stats.Hunger = 90       // above 85
	s.Personality.Gluttony = 0.3 // below 0.4
	res := s.Interact(ActionFeed, "meat")
	if res.Accepted {
		t.Error("should refuse feed when hunger > 85 and gluttony < 0.4")
	}
	if res.Reaction != "refuse" {
		t.Errorf("expected reaction 'refuse', got %q", res.Reaction)
	}
}

func TestFeed_TooFullAcceptedWithHighGluttony(t *testing.T) {
	s := newTestSave()
	s.Stats.Hunger = 90
	s.Personality.Gluttony = 0.6 // above 0.4 threshold
	res := s.Interact(ActionFeed, "meat")
	if !res.Accepted {
		t.Error("high gluttony pet should accept food even when fairly full")
	}
}

func TestFeed_SnackGivesSmallHungerAndMood(t *testing.T) {
	s := newTestSave()
	hungerBefore := s.Stats.Hunger
	moodBefore := s.Stats.Mood
	s.Interact(ActionSnack, "")
	hungerGain := s.Stats.Hunger - hungerBefore
	// snack gives 10 hunger + 3 mood base; also +5 mood from snack bonus
	if hungerGain < 9.9 || hungerGain > 10.1 {
		t.Errorf("snack should add 10 hunger, got %.1f", hungerGain)
	}
	moodGain := s.Stats.Mood - moodBefore
	if moodGain < 7.9 || moodGain > 8.1 {
		t.Errorf("snack should add 8 mood (5 snack + 3 base), got %.1f", moodGain)
	}
}

// --- Play ---

func TestPlay_IncresesMoodDecreasesEnergy(t *testing.T) {
	s := newTestSave()
	moodBefore := s.Stats.Mood
	energyBefore := s.Stats.Energy
	intimacyBefore := s.Stats.Intimacy
	s.Interact(ActionPlay, "")
	if s.Stats.Mood <= moodBefore {
		t.Error("play should increase mood")
	}
	if s.Stats.Energy >= energyBefore {
		t.Error("play should decrease energy")
	}
	if s.Stats.Intimacy <= intimacyBefore {
		t.Error("play should increase intimacy")
	}
}

func TestPlay_RefusedWhenTiredAndLowEnergy(t *testing.T) {
	s := newTestSave()
	s.Stats.Energy = 15           // below 20
	s.Personality.Energy = 0.3    // below 0.5
	res := s.Interact(ActionPlay, "")
	if res.Accepted {
		t.Error("should refuse play when energy < 20 and personality Energy < 0.5")
	}
	if res.Reaction != "tired" {
		t.Errorf("expected reaction 'tired', got %q", res.Reaction)
	}
}

func TestPlay_AcceptedWhenTiredButHighEnergyPersonality(t *testing.T) {
	s := newTestSave()
	s.Stats.Energy = 15
	s.Personality.Energy = 0.8 // high energy personality overrides low stats
	res := s.Interact(ActionPlay, "")
	if !res.Accepted {
		t.Error("high energy personality pet should accept play even when tired")
	}
}

// --- Clean ---

func TestClean_ResetsPoopAndCleanline(t *testing.T) {
	s := newTestSave()
	s.Stats.PoopCount = 5
	s.Stats.Cleanline = 30
	res := s.Interact(ActionClean, "")
	if !res.Accepted {
		t.Error("clean should be accepted")
	}
	if s.Stats.PoopCount != 0 {
		t.Errorf("clean should reset PoopCount to 0, got %d", s.Stats.PoopCount)
	}
	if s.Stats.Cleanline != 100 {
		t.Errorf("clean should set Cleanline to 100, got %.0f", s.Stats.Cleanline)
	}
}

func TestClean_AlreadyClean(t *testing.T) {
	s := newTestSave()
	s.Stats.PoopCount = 0
	s.Stats.Cleanline = 95
	res := s.Interact(ActionClean, "")
	if !res.Accepted {
		t.Error("clean should still be accepted when already clean")
	}
	if res.Reaction != "neutral" {
		t.Errorf("expected reaction 'neutral' when already clean, got %q", res.Reaction)
	}
}

// --- Sleep ---

func TestSleep_SetsEnergyTo100(t *testing.T) {
	s := newTestSave()
	s.Stats.Energy = 20
	res := s.Interact(ActionSleep, "")
	if !res.Accepted {
		t.Error("sleep should be accepted")
	}
	if s.Stats.Energy != 100 {
		t.Errorf("sleep should set energy to 100, got %.0f", s.Stats.Energy)
	}
}

func TestSleep_RefusedWithNightOwlQuirk(t *testing.T) {
	s := newTestSave()
	s.Quirks = []Quirk{{ID: "night_owl", Name: "Night Owl"}}
	res := s.Interact(ActionSleep, "")
	if res.Accepted {
		t.Error("night owl should refuse sleep")
	}
	if res.Reaction != "awake" {
		t.Errorf("expected reaction 'awake', got %q", res.Reaction)
	}
}

func TestSleep_AcceptedWithoutNightOwlQuirk(t *testing.T) {
	s := newTestSave()
	// no quirks
	res := s.Interact(ActionSleep, "")
	if !res.Accepted {
		t.Error("pet without night_owl quirk should accept sleep")
	}
}

// --- Heal ---

func TestHeal_IncreasesHealthBy30(t *testing.T) {
	s := newTestSave()
	s.Stats.Health = 40
	s.Interact(ActionHeal, "")
	if s.Stats.Health < 69.9 || s.Stats.Health > 70.1 {
		t.Errorf("heal should increase health by 30 (40->70), got %.0f", s.Stats.Health)
	}
}

func TestHeal_HealthClampsTo100(t *testing.T) {
	s := newTestSave()
	s.Stats.Health = 80
	s.Interact(ActionHeal, "")
	// health > 80 triggers neutral path, no +30
	// let's test the boundary: health exactly 80 should get healed
	s2 := newTestSave()
	s2.Stats.Health = 75
	s2.Interact(ActionHeal, "")
	if s2.Stats.Health != 100 {
		t.Errorf("heal from 75 should clamp at 100, got %.0f", s2.Stats.Health)
	}
}

func TestHeal_NeutralWhenHealthy(t *testing.T) {
	s := newTestSave()
	s.Stats.Health = 85 // above 80
	res := s.Interact(ActionHeal, "")
	if !res.Accepted {
		t.Error("heal when healthy should still be Accepted=true")
	}
	if res.Reaction != "neutral" {
		t.Errorf("expected reaction 'neutral' when healthy, got %q", res.Reaction)
	}
	// health should NOT have been increased by 30
	if s.Stats.Health > 86 {
		t.Errorf("health should not increase when already healthy, got %.0f", s.Stats.Health)
	}
}

func TestHeal_IncreasesIntimacy(t *testing.T) {
	s := newTestSave()
	s.Stats.Health = 40
	before := s.Stats.Intimacy
	s.Interact(ActionHeal, "")
	if s.Stats.Intimacy <= before {
		t.Error("heal should increase intimacy")
	}
}

// --- Comfort ---

func TestComfort_IncreasesMoodAndIntimacy(t *testing.T) {
	s := newTestSave()
	moodBefore := s.Stats.Mood
	intimacyBefore := s.Stats.Intimacy
	res := s.Interact(ActionComfort, "")
	if !res.Accepted {
		t.Error("comfort should always be accepted")
	}
	if s.Stats.Mood <= moodBefore {
		t.Error("comfort should increase mood")
	}
	if s.Stats.Intimacy <= intimacyBefore {
		t.Error("comfort should increase intimacy")
	}
}

// --- Dead pet ---

func TestInteract_DeadPetAlwaysRefused(t *testing.T) {
	actions := []string{
		ActionFeed, ActionSnack, ActionPlay, ActionClean,
		ActionSleep, ActionHeal, ActionComfort,
	}
	for _, action := range actions {
		s := newTestSave()
		s.Stats.Alive = false
		res := s.Interact(action, "")
		if res.Accepted {
			t.Errorf("dead pet should refuse %q", action)
		}
		if res.Reaction != "dead" {
			t.Errorf("dead pet reacting to %q: expected 'dead', got %q", action, res.Reaction)
		}
	}
}
