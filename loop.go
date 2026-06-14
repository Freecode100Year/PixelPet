package main

import (
	"fmt"
	"math/rand"
	"pixelpet/brain"
	"pixelpet/pet"
	"pixelpet/render"
	"strings"
	"time"
)

func runHeadlessDemo(save *pet.SaveData, mind brain.Brain, renderer render.Renderer, ticks int, start time.Time) {
	fmt.Println("-------- headless demo loop start --------")
	fmt.Println("(production replaces this with a transparent floating window + Ebitengine game loop)")

	behavior := pet.NewBehavior(start.UnixNano())
	limiter := pet.NewProactiveLimiter(3)
	rng := rand.New(rand.NewSource(start.UnixNano()))

	tickSpan := 30 * time.Minute

	for i := 0; i < ticks; i++ {
		save.Stats.Tick(tickSpan, save.Personality, save.Faction)
		save.Faction.ApplyTransition(tickSpan)

		hour := (start.Hour() + i) % 24
		userIdle := i%3 == 0

		switched := behavior.Update(&save.Stats, false, userIdle, hour, save.Personality)

		bubble := ""
		if save.Stats.Hunger < 25 {
			bubble = mind.Speak(brain.Context{
				Save: save, Trigger: brain.TriggerHungry, Hour: hour,
			})
		} else if switched && limiter.Allow() && rng.Float64() < 0.5 {
			bubble = mind.Speak(brain.Context{
				Save: save, Trigger: brain.TriggerIdleTalk, Hour: hour,
			})
		}

		phase := float64(i%4) / 4.0
		anim := render.BuildAnimState(save, behavior.Current, behavior.Facing, phase, bubble)

		fmt.Printf("\n[tick %d | %02d:00 | %s] hunger=%.0f mood=%.0f health=%.0f clean=%.0f energy=%.0f intimacy=%.0f\n",
			i+1, hour, behavior.Current,
			save.Stats.Hunger, save.Stats.Mood, save.Stats.Health,
			save.Stats.Cleanline, save.Stats.Energy, save.Stats.Intimacy)

		if ar, ok := renderer.(*render.ASCIIRenderer); ok {
			fmt.Print(indent(ar.RenderToString(anim)))
		} else {
			t := render.ComputeTransform(anim)
			fmt.Printf("    [procedural anim] offsetY=%.2f scaleX=%.2f scaleY=%.2f rot=%.2f\n",
				t.OffsetY, t.ScaleX, t.ScaleY, t.Rotation)
		}
		if bubble != "" {
			fmt.Printf("    > %s\n", bubble)
		}

		if !save.Stats.Alive {
			fmt.Printf("\n  %s has passed away... (lived %d days)\n", save.Identity.Name, save.Stats.AgeDays)
			save.Graveyard = append(save.Graveyard, pet.Tombstone{
				Name: save.Identity.Name, AgeDays: save.Stats.AgeDays,
				Faction: save.Faction.Alignment, DiedAt: time.Now(),
				Epitaph: "A digital life that was dearly loved.",
			})
			break
		}
	}
	fmt.Println("\n-------- demo loop end --------")
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = "    " + lines[i]
	}
	return strings.Join(lines, "\n") + "\n"
}
