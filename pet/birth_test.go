package pet

import "testing"

func TestHatch_ValidDefaults(t *testing.T) {
	s := Hatch(BirthOptions{}, 42)

	if !s.Stats.Alive {
		t.Fatal("Alive should be true")
	}
	if s.Stats.Health != 100 {
		t.Fatalf("Health = %v, want 100", s.Stats.Health)
	}
	if s.Stats.Hunger != 80 {
		t.Fatalf("Hunger = %v, want 80", s.Stats.Hunger)
	}
	if s.Stats.AgeDays != 0 {
		t.Fatalf("AgeDays = %d, want 0", s.Stats.AgeDays)
	}
	if s.Version != CurrentSaveVersion {
		t.Fatalf("Version = %d, want %d", s.Version, CurrentSaveVersion)
	}
}

func TestHatch_NameDefaultsToDigitalPet(t *testing.T) {
	s := Hatch(BirthOptions{Name: ""}, 1)
	if s.Identity.Name != "Digital Pet" {
		t.Fatalf("Name = %q, want %q", s.Identity.Name, "Digital Pet")
	}
}

func TestHatch_CustomName(t *testing.T) {
	s := Hatch(BirthOptions{Name: "Buddy"}, 1)
	if s.Identity.Name != "Buddy" {
		t.Fatalf("Name = %q, want %q", s.Identity.Name, "Buddy")
	}
}

func TestHatch_InvalidFactionDefaultsToAngel(t *testing.T) {
	for _, faction := range []string{"", "unknown", "neutral"} {
		s := Hatch(BirthOptions{InitialFaction: faction}, 1)
		if s.Faction.Alignment != FactionAngel {
			t.Fatalf("faction %q -> Alignment = %q, want %q", faction, s.Faction.Alignment, FactionAngel)
		}
	}
}

func TestHatch_DemonFactionKept(t *testing.T) {
	s := Hatch(BirthOptions{InitialFaction: FactionDemon}, 1)
	if s.Faction.Alignment != FactionDemon {
		t.Fatalf("Alignment = %q, want %q", s.Faction.Alignment, FactionDemon)
	}
}

func TestHatch_PersonalityInRange(t *testing.T) {
	s := Hatch(BirthOptions{}, 99)
	axes := []struct {
		name string
		val  float64
	}{
		{"Kindness", s.Personality.Kindness},
		{"Stability", s.Personality.Stability},
		{"Sincerity", s.Personality.Sincerity},
		{"Loyalty", s.Personality.Loyalty},
		{"Empathy", s.Personality.Empathy},
		{"Energy", s.Personality.Energy},
		{"Gluttony", s.Personality.Gluttony},
	}
	for _, a := range axes {
		if a.val < 0 || a.val > 1 {
			t.Fatalf("%s = %v, out of [0,1]", a.name, a.val)
		}
	}
}

func TestHatch_QuirkCount(t *testing.T) {
	// Run several seeds; quirk count should be 1-3.
	for seed := int64(0); seed < 50; seed++ {
		s := Hatch(BirthOptions{}, seed)
		n := len(s.Quirks)
		if n < 1 || n > 3 {
			t.Fatalf("seed %d: quirk count = %d, want 1-3", seed, n)
		}
	}
}

func TestHasQuirk(t *testing.T) {
	s := Hatch(BirthOptions{}, 42)
	if len(s.Quirks) == 0 {
		t.Fatal("expected at least 1 quirk")
	}
	assignedID := s.Quirks[0].ID
	if !s.HasQuirk(assignedID) {
		t.Fatalf("HasQuirk(%q) = false, want true", assignedID)
	}
	if s.HasQuirk("nonexistent_quirk_xyz") {
		t.Fatal("HasQuirk returned true for unassigned quirk")
	}
}

func TestHatch_DifferentSeedsDifferentPersonalities(t *testing.T) {
	a := Hatch(BirthOptions{}, 1)
	b := Hatch(BirthOptions{}, 2)
	same := a.Personality.Kindness == b.Personality.Kindness &&
		a.Personality.Stability == b.Personality.Stability &&
		a.Personality.Sincerity == b.Personality.Sincerity &&
		a.Personality.Loyalty == b.Personality.Loyalty &&
		a.Personality.Empathy == b.Personality.Empathy &&
		a.Personality.Energy == b.Personality.Energy &&
		a.Personality.Gluttony == b.Personality.Gluttony
	if same {
		t.Fatal("seeds 1 and 2 produced identical personalities")
	}
}
