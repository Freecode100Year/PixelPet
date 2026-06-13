package pet

import (
	"math/rand"
	"time"
)

// ============================================================================
// 出生系统 —— 孵化一只新宠物。
//
// 性格七轴随机摇骰子 + 怪癖随机抽取 = 每只独一无二。
// 这是"我的宠物"感的起点:它的本性不是你设计的,是它生来如此。
// ============================================================================

// 怪癖池 —— 出生时随机抽 1~3 个。这些是"自主+不完美"的具体载体。
var quirkPool = []Quirk{
	{ID: "picky_eater", Name: "挑食,讨厌某种食物"},
	{ID: "scared_of_fast_cursor", Name: "怕鼠标快速晃动"},
	{ID: "weird_sleeper", Name: "睡姿很奇怪"},
	{ID: "night_owl", Name: "夜猫子,深夜特别精神"},
	{ID: "early_bird", Name: "早起鸟,清晨最活跃"},
	{ID: "attention_seeker", Name: "爱装病求关注"},
	{ID: "food_hoarder", Name: "喜欢藏食物"},
	{ID: "cuddle_bug", Name: "特别爱蹭人"},
	{ID: "drama_queen", Name: "一点小事反应很大"},
	{ID: "explorer", Name: "爱到处乱走探索"},
	{ID: "shy", Name: "怕生,陌生操作会躲"},
	{ID: "show_off", Name: "爱炫耀,喜欢被夸"},
}

// BirthOptions 玩家在孵化时可指定的选项。
type BirthOptions struct {
	Name            string // 留空则用默认
	Gender          string // 留空则 agender
	Pronoun         string // 留空则随 Gender
	InitialFaction  string // 玩家初始选择天使/恶魔阵营(必选其一)
	SpriteMode      string // pixel(默认)/ ascii / custom
	CustomSpritePath string
}

// Hatch 孵化一只新宠物,返回全新存档。
func Hatch(opts BirthOptions, seed int64) *SaveData {
	rng := rand.New(rand.NewSource(seed))
	now := time.Now()

	// --- 身份层:玩家可设,给默认 ---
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

	// --- 本性层:七轴随机摇,这是出生定死的种子 ---
	personality := Personality{
		Kindness:  rng.Float64(),
		Stability: rng.Float64(),
		Sincerity: rng.Float64(),
		Loyalty:   rng.Float64(),
		Empathy:   rng.Float64(),
		Energy:    rng.Float64(),
		Gluttony:  rng.Float64(),
	}

	// --- 怪癖:随机抽 1~3 个不重复 ---
	quirks := pickQuirks(rng, 1+rng.Intn(3))

	// --- 阵营层:玩家初始选择 ---
	alignment := opts.InitialFaction
	if alignment != FactionAngel && alignment != FactionDemon {
		alignment = FactionAngel // 兜底
	}

	// --- 外形 ---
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
			Transition:  1.0, // 初始阵营无需转化,直接到位
			SwitchCount: 0,
		},
		Stats: Stats{
			Hunger:    80,
			Mood:      80,
			Cleanline: 100,
			Health:    100,
			Energy:    90,
			Intimacy:  10, // 亲密度从低起步,要靠养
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

// HasQuirk 查询宠物是否有某怪癖(行为系统用)。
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
