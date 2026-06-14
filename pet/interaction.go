package pet

import "pixelpet/locale"

const (
	ActionFeed    = "feed"
	ActionSnack   = "snack"
	ActionPlay    = "play"
	ActionClean   = "clean"
	ActionSleep   = "sleep"
	ActionHeal    = "heal"
	ActionComfort = "comfort"
	ActionNeglect = "neglect"
)

type InteractionResult struct {
	Accepted bool
	Reaction string
	Message  string
}

func (s *SaveData) Interact(action string, foodID string) InteractionResult {
	if !s.Stats.Alive {
		return InteractionResult{Accepted: false, Reaction: "dead", Message: "..."}
	}

	switch action {
	case ActionFeed, ActionSnack:
		return s.handleFeed(action, foodID)
	case ActionPlay:
		return s.handlePlay()
	case ActionClean:
		return s.handleClean()
	case ActionSleep:
		return s.handleSleep()
	case ActionHeal:
		return s.handleHeal()
	case ActionComfort:
		return s.handleComfort()
	}
	return InteractionResult{Accepted: false, Reaction: "confused"}
}

func (s *SaveData) handleFeed(action, foodID string) InteractionResult {
	p := s.Personality

	if s.HasQuirk("picky_eater") && foodID == "veggie" && p.Gluttony < 0.5 {
		return InteractionResult{Accepted: false, Reaction: "refuse",
			Message: locale.T("interact_refuse_food")}
	}
	if s.Stats.Hunger > 85 && p.Gluttony < 0.4 {
		return InteractionResult{Accepted: false, Reaction: "refuse",
			Message: locale.T("interact_too_full")}
	}

	gain := 25.0
	if action == ActionSnack {
		gain = 10.0
		s.Stats.Mood += 5
	} else {
		switch foodID {
		case "meat":
			gain = 30.0
		case "veggie":
			gain = 20.0
			s.Stats.Health += 3
		case "sweet":
			gain = 15.0
			s.Stats.Mood += 8
		}
	}
	if s.HasQuirk("food_hoarder") {
		gain *= 0.8
	}
	s.Stats.Hunger += gain
	s.Stats.Mood += 3
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionFeed, s.Faction)

	return InteractionResult{Accepted: true, Reaction: "happy"}
}

func (s *SaveData) handlePlay() InteractionResult {
	p := s.Personality

	if s.Stats.Energy < 20 && p.Energy < 0.5 {
		return InteractionResult{Accepted: false, Reaction: "tired",
			Message: locale.T("interact_too_tired")}
	}
	if p.Loyalty < 0.3 && p.Energy < 0.3 && s.Stats.Mood > 40 {
		return InteractionResult{Accepted: false, Reaction: "aloof",
			Message: locale.T("interact_aloof")}
	}

	s.Stats.Mood += 15
	s.Stats.Energy -= 10
	s.Stats.Intimacy += 1.5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionPlay, s.Faction)

	return InteractionResult{Accepted: true, Reaction: "playful"}
}

func (s *SaveData) handleClean() InteractionResult {
	if s.Stats.PoopCount == 0 && s.Stats.Cleanline > 80 {
		return InteractionResult{Accepted: true, Reaction: "neutral",
			Message: locale.T("interact_already_clean")}
	}
	s.Stats.PoopCount = 0
	s.Stats.Cleanline = 100
	s.Stats.Mood += 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionClean, s.Faction)
	return InteractionResult{Accepted: true, Reaction: "relieved"}
}

func (s *SaveData) handleSleep() InteractionResult {
	if s.HasQuirk("night_owl") {
		return InteractionResult{Accepted: false, Reaction: "awake",
			Message: locale.T("interact_not_sleepy")}
	}
	s.Stats.Energy = 100
	s.Stats.Mood += 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionSleep, s.Faction)
	return InteractionResult{Accepted: true, Reaction: "sleepy"}
}

func (s *SaveData) handleHeal() InteractionResult {
	if s.Stats.Health > 80 {
		return InteractionResult{Accepted: true, Reaction: "neutral",
			Message: locale.T("interact_healthy")}
	}
	s.Stats.Health += 30
	s.Stats.Mood -= 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionHeal, s.Faction)
	s.Stats.Intimacy += 3
	return InteractionResult{Accepted: true, Reaction: "grateful"}
}

func (s *SaveData) handleComfort() InteractionResult {
	s.Stats.Mood += 12
	s.Stats.Intimacy += 2
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionComfort, s.Faction)
	return InteractionResult{Accepted: true, Reaction: "warmed"}
}

func (s *SaveData) RegisterNeglect() {
	s.Stats.Intimacy -= 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionNeglect, s.Faction)
}
