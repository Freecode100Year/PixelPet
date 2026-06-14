package pet

import "time"

type SaveData struct {
	Version     int          `json:"version"`
	Identity    Identity     `json:"identity"`
	Personality Personality  `json:"personality"`
	Faction     Faction      `json:"faction"`
	Stats       Stats        `json:"stats"`
	Quirks      []Quirk      `json:"quirks"`
	Sprite      SpriteConfig `json:"sprite"`
	Graveyard   []Tombstone  `json:"graveyard"`
	LastSeen    time.Time    `json:"last_seen"`
	Birthday    time.Time    `json:"birthday"`
}

type Identity struct {
	Name    string `json:"name"`
	Gender  string `json:"gender"`
	Pronoun string `json:"pronoun"`
}

const (
	GenderAgender     = "agender"
	GenderMale        = "male"
	GenderFemale      = "female"
	GenderNonbinary   = "nonbinary"
	GenderGenderqueer = "genderqueer"
	GenderGenderfluid = "genderfluid"
	GenderTransgender = "transgender"
)

// Personality: 7-axis spectrum. Born fixed, drifts very slowly through long-term care.
type Personality struct {
	Kindness  float64 `json:"kindness"`  // 1=kind 0=selfish
	Stability float64 `json:"stability"` // 1=stable 0=moody
	Sincerity float64 `json:"sincerity"` // 1=honest 0=sneaky
	Loyalty   float64 `json:"loyalty"`   // 1=clingy 0=aloof
	Empathy   float64 `json:"empathy"`   // 1=empathetic 0=oblivious
	Energy    float64 `json:"energy"`    // 1=energetic 0=lazy
	Gluttony  float64 `json:"gluttony"`  // 1=foodie 0=picky
}

type Faction struct {
	Alignment   string  `json:"alignment"`
	Transition  float64 `json:"transition"`
	SwitchCount int     `json:"switch_count"`
}

const (
	FactionAngel = "angel"
	FactionDemon = "demon"
	FactionChaos = "chaos"
)

type Stats struct {
	Hunger    float64 `json:"hunger"`
	Mood      float64 `json:"mood"`
	Cleanline float64 `json:"cleanline"`
	Health    float64 `json:"health"`
	Energy    float64 `json:"energy"`
	Intimacy  float64 `json:"intimacy"`
	AgeDays   int     `json:"age_days"`
	PoopCount int     `json:"poop_count"`
	Alive     bool    `json:"alive"`
}

type Quirk struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SpriteConfig struct {
	Mode             string `json:"mode"`
	CustomPath       string `json:"custom_path"`
	ApplyFactionGear bool   `json:"apply_faction_gear"`
}

const (
	SpritePixel  = "pixel"
	SpriteASCII  = "ascii"
	SpriteCustom = "custom"
)

type Tombstone struct {
	Name    string    `json:"name"`
	AgeDays int       `json:"age_days"`
	Faction string    `json:"faction"`
	DiedAt  time.Time `json:"died_at"`
	Epitaph string    `json:"epitaph"`
}

const CurrentSaveVersion = 1
