package brain

import (
	"pixelpet/locale"
	"pixelpet/pet"
)

type Context struct {
	Save       *pet.SaveData
	Trigger    string
	Reaction   string
	OfflineMsg string
	Hour       int
}

const (
	TriggerClicked    = "clicked"
	TriggerStateShift = "state_shift"
	TriggerIdleTalk   = "idle_talk"
	TriggerGreeting   = "greeting"
	TriggerRefuse     = "refuse"
	TriggerHungry     = "hungry"
)

type Brain interface {
	Speak(ctx Context) string
	Name() string
}

func ToneTag(p pet.Personality, f pet.Faction) string {
	demonish := f.Alignment == pet.FactionDemon

	switch {
	case p.Kindness > 0.6 && p.Empathy > 0.6:
		if demonish {
			return "softie_demon"
		}
		return "gentle"
	case p.Stability < 0.35:
		return "moody"
	case p.Loyalty < 0.35:
		return "aloof"
	case p.Energy > 0.65:
		if demonish {
			return "mischievous"
		}
		return "bubbly"
	case p.Sincerity < 0.4:
		return "sly"
	default:
		if demonish {
			return "cheeky"
		}
		return "sweet"
	}
}

func PersonaDescription(s *pet.SaveData) string {
	p := s.Personality
	desc := locale.T("persona_prefix")
	desc += personaAxis("persona_kind_high", "persona_kind_low", p.Kindness)
	desc += personaAxis("persona_stable_high", "persona_stable_low", p.Stability)
	desc += personaAxis("persona_sincere_high", "persona_sincere_low", p.Sincerity)
	desc += personaAxis("persona_loyal_high", "persona_loyal_low", p.Loyalty)
	desc += personaAxis("persona_empathy_high", "persona_empathy_low", p.Empathy)
	desc += personaAxis("persona_energy_high", "persona_energy_low", p.Energy)
	desc += personaAxis("persona_gluttony_high", "persona_gluttony_low", p.Gluttony)

	if s.Faction.Alignment == pet.FactionAngel {
		desc += locale.T("persona_angel")
	} else if s.Faction.Alignment == pet.FactionDemon {
		desc += locale.T("persona_demon")
	}
	for _, q := range s.Quirks {
		desc += locale.T("persona_quirk_prefix") + locale.T("quirk_"+q.ID) + ". "
	}
	return desc
}

func personaAxis(highKey, lowKey string, v float64) string {
	switch {
	case v > 0.66:
		return locale.T(highKey)
	case v < 0.33:
		return locale.T(lowKey)
	default:
		return ""
	}
}
