package render

import "pixelpet/pet"

type AnimState struct {
	Behavior   string
	Facing     int
	Frame      int
	Phase      float64
	LifeStage  string
	Faction    string
	Transition float64
	ShowPoop   int
	ShowSweat  bool
	ShowZzz    bool
	ShowHeart  bool
	Bubble     string
}

type Renderer interface {
	Draw(target any, st AnimState)
	Mode() string
}

func NewRenderer(cfg pet.SpriteConfig) Renderer {
	switch cfg.Mode {
	case pet.SpriteASCII:
		return NewASCIIRenderer()
	case pet.SpriteCustom:
		return NewCustomRenderer(cfg.CustomPath, cfg.ApplyFactionGear)
	default:
		return NewPixelRenderer()
	}
}

func BuildAnimState(s *pet.SaveData, behavior string, facing int, phase float64, bubble string) AnimState {
	return AnimState{
		Behavior:   behavior,
		Facing:     facing,
		Frame:      int(phase * 4),
		Phase:      phase,
		LifeStage:  s.Stats.LifeStage(),
		Faction:    s.Faction.Alignment,
		Transition: s.Faction.Transition,
		ShowPoop:   s.Stats.PoopCount,
		ShowSweat:  s.Stats.Health < 40,
		ShowZzz:    behavior == "sleep",
		ShowHeart:  behavior == "eat" || behavior == "comfort",
		Bubble:     bubble,
	}
}
