package pet

import (
	"math"
	"testing"
)

func basePerson() Personality {
	return Personality{
		Kindness: 0.5, Stability: 0.5, Sincerity: 0.5,
		Loyalty: 0.5, Empathy: 0.5, Energy: 0.5, Gluttony: 0.5,
	}
}

// neutralFaction produces no faction bonus.
func neutralFaction() Faction {
	return Faction{Alignment: "neutral", Transition: 1.0}
}

func near(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}

func TestDrift_Feed(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionFeed, neutralFaction())
	if !near(p.Stability, 0.5+driftStep, 1e-9) {
		t.Fatalf("Stability = %v, want %v", p.Stability, 0.5+driftStep)
	}
	if !near(p.Loyalty, 0.5+driftStep, 1e-9) {
		t.Fatalf("Loyalty = %v, want %v", p.Loyalty, 0.5+driftStep)
	}
}

func TestDrift_Play(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionPlay, neutralFaction())
	if !near(p.Energy, 0.5+driftStep, 1e-9) {
		t.Fatalf("Energy = %v, want %v", p.Energy, 0.5+driftStep)
	}
}

func TestDrift_Clean(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionClean, neutralFaction())
	if !near(p.Sincerity, 0.5+driftStep*0.5, 1e-9) {
		t.Fatalf("Sincerity = %v, want %v", p.Sincerity, 0.5+driftStep*0.5)
	}
}

func TestDrift_Heal(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionHeal, neutralFaction())
	if !near(p.Loyalty, 0.5+driftStep*2, 1e-9) {
		t.Fatalf("Loyalty = %v, want %v", p.Loyalty, 0.5+driftStep*2)
	}
	if !near(p.Empathy, 0.5+driftStep, 1e-9) {
		t.Fatalf("Empathy = %v, want %v", p.Empathy, 0.5+driftStep)
	}
}

func TestDrift_Comfort(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionComfort, neutralFaction())
	if !near(p.Empathy, 0.5+driftStep*1.5, 1e-9) {
		t.Fatalf("Empathy = %v, want %v", p.Empathy, 0.5+driftStep*1.5)
	}
	if !near(p.Kindness, 0.5+driftStep, 1e-9) {
		t.Fatalf("Kindness = %v, want %v", p.Kindness, 0.5+driftStep)
	}
}

func TestDrift_Sleep(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionSleep, neutralFaction())
	if !near(p.Stability, 0.5+driftStep*0.5, 1e-9) {
		t.Fatalf("Stability = %v, want %v", p.Stability, 0.5+driftStep*0.5)
	}
	if !near(p.Energy, 0.5-driftStep*0.5, 1e-9) {
		t.Fatalf("Energy = %v, want %v", p.Energy, 0.5-driftStep*0.5)
	}
}

func TestDrift_Neglect(t *testing.T) {
	p := basePerson()
	p.DriftFromCare(ActionNeglect, neutralFaction())
	if !near(p.Kindness, 0.5-driftStep*1.5, 1e-9) {
		t.Fatalf("Kindness = %v, want %v", p.Kindness, 0.5-driftStep*1.5)
	}
	if !near(p.Loyalty, 0.5-driftStep*1.5, 1e-9) {
		t.Fatalf("Loyalty = %v, want %v", p.Loyalty, 0.5-driftStep*1.5)
	}
	if !near(p.Stability, 0.5-driftStep, 1e-9) {
		t.Fatalf("Stability = %v, want %v", p.Stability, 0.5-driftStep)
	}
}

func TestDrift_AngelFactionBonus(t *testing.T) {
	p := basePerson()
	angel := Faction{Alignment: FactionAngel, Transition: 1.0}
	p.DriftFromCare(ActionFeed, angel)
	// Feed gives +driftStep to stability & loyalty; angel adds +0.3*driftStep to kindness & empathy
	if !near(p.Kindness, 0.5+driftStep*0.3, 1e-9) {
		t.Fatalf("Kindness = %v, want %v", p.Kindness, 0.5+driftStep*0.3)
	}
	if !near(p.Empathy, 0.5+driftStep*0.3, 1e-9) {
		t.Fatalf("Empathy = %v, want %v", p.Empathy, 0.5+driftStep*0.3)
	}
}

func TestDrift_DemonFactionBonus(t *testing.T) {
	p := basePerson()
	demon := Faction{Alignment: FactionDemon, Transition: 1.0}
	p.DriftFromCare(ActionFeed, demon)
	if !near(p.Kindness, 0.5-driftStep*0.3, 1e-9) {
		t.Fatalf("Kindness = %v, want %v", p.Kindness, 0.5-driftStep*0.3)
	}
	if !near(p.Sincerity, 0.5-driftStep*0.3, 1e-9) {
		t.Fatalf("Sincerity = %v, want %v", p.Sincerity, 0.5-driftStep*0.3)
	}
}

func TestDrift_ClampUpper(t *testing.T) {
	p := basePerson()
	p.Energy = 0.999
	p.DriftFromCare(ActionPlay, neutralFaction())
	if p.Energy > 1.0 {
		t.Fatalf("Energy = %v, exceeds 1.0", p.Energy)
	}
}

func TestDrift_ClampLower(t *testing.T) {
	p := basePerson()
	p.Kindness = 0.001
	p.Loyalty = 0.001
	p.Stability = 0.001
	p.DriftFromCare(ActionNeglect, neutralFaction())
	if p.Kindness < 0 {
		t.Fatalf("Kindness = %v, below 0", p.Kindness)
	}
	if p.Loyalty < 0 {
		t.Fatalf("Loyalty = %v, below 0", p.Loyalty)
	}
	if p.Stability < 0 {
		t.Fatalf("Stability = %v, below 0", p.Stability)
	}
}

func TestEvolution_Chaos(t *testing.T) {
	s := &SaveData{
		Faction: Faction{Alignment: FactionChaos},
	}
	if f := s.EvolutionForm(); f != "chaos_form" {
		t.Fatalf("got %q, want chaos_form", f)
	}
}

func TestEvolution_Seraph(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Kindness: 0.8, Empathy: 0.8},
		Faction:     Faction{Alignment: FactionAngel},
		Stats:       Stats{Intimacy: 70},
	}
	if f := s.EvolutionForm(); f != "seraph_form" {
		t.Fatalf("got %q, want seraph_form", f)
	}
}

func TestEvolution_FallenAngel(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Kindness: 0.2},
		Faction:     Faction{Alignment: FactionAngel},
		Stats:       Stats{Intimacy: 20},
	}
	if f := s.EvolutionForm(); f != "fallen_angel_form" {
		t.Fatalf("got %q, want fallen_angel_form", f)
	}
}

func TestEvolution_Imp(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Sincerity: 0.2, Energy: 0.8, Kindness: 0.3},
		Faction:     Faction{Alignment: FactionDemon},
	}
	if f := s.EvolutionForm(); f != "imp_form" {
		t.Fatalf("got %q, want imp_form", f)
	}
}

func TestEvolution_SoftieDemon(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Kindness: 0.8, Sincerity: 0.5, Energy: 0.3},
		Faction:     Faction{Alignment: FactionDemon},
	}
	if f := s.EvolutionForm(); f != "softie_demon_form" {
		t.Fatalf("got %q, want softie_demon_form", f)
	}
}

func TestEvolution_DefaultAngel(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Kindness: 0.5, Empathy: 0.5},
		Faction:     Faction{Alignment: FactionAngel},
		Stats:       Stats{Intimacy: 30},
	}
	if f := s.EvolutionForm(); f != "angel_form" {
		t.Fatalf("got %q, want angel_form", f)
	}
}

func TestEvolution_DefaultDemon(t *testing.T) {
	s := &SaveData{
		Personality: Personality{Kindness: 0.5, Sincerity: 0.5, Energy: 0.5},
		Faction:     Faction{Alignment: FactionDemon},
	}
	if f := s.EvolutionForm(); f != "demon_form" {
		t.Fatalf("got %q, want demon_form", f)
	}
}
