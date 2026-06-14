package pet

import (
	"math/rand"
	"time"
)

var quirkPool = []Quirk{
	{ID: "picky_eater", Name: "Picky eater, hates certain foods"},
	{ID: "scared_of_fast_cursor", Name: "Scared of fast cursor movement"},
	{ID: "weird_sleeper", Name: "Sleeps in weird positions"},
	{ID: "night_owl", Name: "Night owl, energetic after dark"},
	{ID: "early_bird", Name: "Early bird, most active at dawn"},
	{ID: "attention_seeker", Name: "Fakes illness for attention"},
	{ID: "food_hoarder", Name: "Likes to hoard food"},
	{ID: "cuddle_bug", Name: "Loves to snuggle"},
	{ID: "drama_queen", Name: "Overreacts to everything"},
	{ID: "explorer", Name: "Loves to wander around"},
	{ID: "shy", Name: "Shy around new things"},
	{ID: "show_off", Name: "Show-off, loves compliments"},
}

type BirthOptions struct {
	Name             string
	Gender           string
	Pronoun          string
	InitialFaction   string
	SpriteMode       string
	CustomSpritePath string
}

func Hatch(opts BirthOptions, seed int64) *SaveData {
	rng := rand.New(rand.NewSource(seed))
	now := time.Now()

	name := opts.Name
	if name == "" {
		name = "Digital Pet"
	}
	gender := opts.Gender
	if gender == "" {
		gender = GenderAgender
	}
	pronoun := opts.Pronoun
	if pronoun == "" {
		pronoun = pronounFor(gender)
	}

	personality := Personality{
		Kindness:  rng.Float64(),
		Stability: rng.Float64(),
		Sincerity: rng.Float64(),
		Loyalty:   rng.Float64(),
		Empathy:   rng.Float64(),
		Energy:    rng.Float64(),
		Gluttony:  rng.Float64(),
	}

	quirks := pickQuirks(rng, 1+rng.Intn(3))

	alignment := opts.InitialFaction
	if alignment != FactionAngel && alignment != FactionDemon {
		alignment = FactionAngel
	}

	mode := opts.SpriteMode
	if mode == "" {
		mode = SpritePixel
	}

	return &SaveData{
		Version: CurrentSaveVersion,
		Identity: Identity{
			Name:    name,
			Gender:  gender,
			Pronoun: pronoun,
		},
		Personality: personality,
		Faction: Faction{
			Alignment:   alignment,
			Transition:  1.0,
			SwitchCount: 0,
		},
		Stats: Stats{
			Hunger:    80,
			Mood:      80,
			Cleanline: 100,
			Health:    100,
			Energy:    90,
			Intimacy:  10,
			AgeDays:   0,
			PoopCount: 0,
			Alive:     true,
		},
		Quirks: quirks,
		Sprite: SpriteConfig{
			Mode:             mode,
			CustomPath:       opts.CustomSpritePath,
			ApplyFactionGear: true,
		},
		Graveyard: []Tombstone{},
		LastSeen:  now,
		Birthday:  now,
	}
}

func (s *SaveData) HasQuirk(id string) bool {
	for _, q := range s.Quirks {
		if q.ID == id {
			return true
		}
	}
	return false
}

func pickQuirks(rng *rand.Rand, n int) []Quirk {
	if n > len(quirkPool) {
		n = len(quirkPool)
	}
	idx := rng.Perm(len(quirkPool))[:n]
	out := make([]Quirk, 0, n)
	for _, i := range idx {
		out = append(out, quirkPool[i])
	}
	return out
}

func pronounFor(gender string) string {
	switch gender {
	case GenderMale:
		return "he/him"
	case GenderFemale:
		return "she/her"
	default:
		return "they/them"
	}
}
