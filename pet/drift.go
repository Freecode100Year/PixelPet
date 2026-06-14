package pet

const driftStep = 0.003

// DriftFromCare nudges personality axes based on a care action.
func (p *Personality) DriftFromCare(action string, f Faction) {
	switch action {
	case ActionFeed:
		nudge(&p.Stability, +driftStep)
		nudge(&p.Loyalty, +driftStep)
	case ActionPlay:
		nudge(&p.Energy, +driftStep)
	case ActionClean:
		nudge(&p.Sincerity, +driftStep*0.5)
	case ActionHeal:
		nudge(&p.Loyalty, +driftStep*2)
		nudge(&p.Empathy, +driftStep)
	case ActionComfort:
		nudge(&p.Empathy, +driftStep*1.5)
		nudge(&p.Kindness, +driftStep)
	case ActionSleep:
		nudge(&p.Stability, +driftStep*0.5)
		nudge(&p.Energy, -driftStep*0.5)
	case ActionNeglect:
		nudge(&p.Kindness, -driftStep*1.5)
		nudge(&p.Loyalty, -driftStep*1.5)
		nudge(&p.Stability, -driftStep)
	}

	switch f.Alignment {
	case FactionAngel:
		nudge(&p.Kindness, +driftStep*0.3)
		nudge(&p.Empathy, +driftStep*0.3)
	case FactionDemon:
		nudge(&p.Kindness, -driftStep*0.3)
		nudge(&p.Sincerity, -driftStep*0.3)
	}
}

func nudge(v *float64, delta float64) {
	*v += delta
	if *v > 1.0 {
		*v = 1.0
	}
	if *v < 0.0 {
		*v = 0.0
	}
}

func (s *SaveData) EvolutionForm() string {
	p := s.Personality
	switch s.Faction.Alignment {
	case FactionChaos:
		return "chaos_form"
	case FactionAngel:
		if p.Kindness > 0.6 && p.Empathy > 0.6 && s.Stats.Intimacy > 60 {
			return "seraph_form"
		}
		if p.Kindness < 0.4 {
			return "fallen_angel_form"
		}
		return "angel_form"
	case FactionDemon:
		if p.Sincerity < 0.4 && p.Energy > 0.6 {
			return "imp_form"
		}
		if p.Kindness > 0.6 {
			return "softie_demon_form"
		}
		return "demon_form"
	}
	return "default_form"
}
