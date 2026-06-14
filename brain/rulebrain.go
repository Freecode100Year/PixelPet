package brain

import (
	"math/rand"
	"pixelpet/locale"
	"pixelpet/pet"
)

type RuleBrain struct {
	rng *rand.Rand
}

func NewRuleBrain(seed int64) *RuleBrain {
	return &RuleBrain{rng: rand.New(rand.NewSource(seed))}
}

func (b *RuleBrain) Name() string { return "RuleBrain" }

func (b *RuleBrain) Speak(ctx Context) string {
	tone := ToneTag(ctx.Save.Personality, ctx.Save.Faction)

	if ctx.Trigger == TriggerGreeting && ctx.OfflineMsg != "" {
		return ctx.OfflineMsg
	}

	lines := pickLineSet(ctx.Trigger, tone, ctx.Hour)
	if len(lines) == 0 {
		lines = pickLineSet(ctx.Trigger, "sweet", ctx.Hour)
	}
	if len(lines) == 0 {
		return "..."
	}
	return lines[b.rng.Intn(len(lines))]
}

func pickLineSet(trigger, tone string, hour int) []string {
	if trigger == TriggerIdleTalk && (hour >= 23 || hour < 5) {
		if l := locale.NightLines(tone); len(l) > 0 {
			return l
		}
		if l := locale.NightLines("sweet"); len(l) > 0 {
			return l
		}
	}
	if l := locale.Dialog(trigger, tone); len(l) > 0 {
		return l
	}
	return nil
}

var _ = pet.FactionAngel
