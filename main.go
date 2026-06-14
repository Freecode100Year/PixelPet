package main

import (
	"flag"
	"fmt"
	"os"
	"pixelpet/backup"
	"pixelpet/brain"
	"pixelpet/editor"
	"pixelpet/locale"
	"pixelpet/pet"
	"pixelpet/render"
	"time"
)

func main() {
	var (
		hatchFlag    = flag.Bool("hatch", false, "hatch a new pet (will prompt before overwriting existing save)")
		factionFlag  = flag.String("faction", "angel", "initial faction: angel | demon")
		nameFlag     = flag.String("name", "", "pet name")
		spriteFlag   = flag.String("sprite", "pixel", "appearance: pixel | ascii | custom")
		customFlag   = flag.String("custom", "", "custom sprite path (when --sprite=custom)")
		ticksFlag    = flag.Int("ticks", 5, "headless demo: number of ticks to simulate")
		headlessFlag = flag.Bool("headless", false, "headless demo mode (no window)")
		editorFlag   = flag.Bool("editor", false, "launch pixel editor (browser-based sprite painter)")
	)
	flag.Parse()

	if *editorFlag {
		if err := editor.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "editor exited:", err)
		}
		return
	}

	cfg, err := backup.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config warning:", err)
	}

	locale.Set(cfg.Lang)

	save := loadOrCreate(cfg, *hatchFlag, pet.BirthOptions{
		Name:             *nameFlag,
		InitialFaction:   *factionFlag,
		SpriteMode:       *spriteFlag,
		CustomSpritePath: *customFlag,
	})

	now := time.Now()
	offlineMsg := save.Stats.SettleOffline(save.LastSeen, now, save.Personality, save.Faction)
	save.Faction.ApplyTransition(now.Sub(save.LastSeen))

	seed := now.UnixNano()
	rule := brain.NewRuleBrain(seed)
	var mind brain.Brain = rule
	if cfg.LLM != nil && cfg.LLM.BaseURL != "" {
		mind = brain.NewLLMBrain(*cfg.LLM, rule)
		fmt.Println("dialogue engine:", mind.Name())
	} else {
		fmt.Println("dialogue engine: RuleBrain (default, works offline)")
	}

	renderer := render.NewRenderer(save.Sprite)
	fmt.Printf("render mode: %s | life stage: %s | evolution: %s\n",
		renderer.Mode(), save.Stats.LifeStage(), save.EvolutionForm())

	if save.Stats.Alive {
		greeting := mind.Speak(brain.Context{
			Save: save, Trigger: brain.TriggerGreeting,
			OfflineMsg: offlineMsg, Hour: now.Hour(),
		})
		fmt.Printf("\n[%s] %s\n\n", save.Identity.Name, greeting)
	} else {
		fmt.Printf("\n[%s] has passed away... (lived %d days)\n\n", save.Identity.Name, save.Stats.AgeDays)
	}

	if *headlessFlag || *spriteFlag == "ascii" {
		runHeadlessDemo(save, mind, renderer, *ticksFlag, now)
	} else {
		saveFn := func(s *pet.SaveData) {
			_ = backup.Save(s)
		}
		if err := render.RunWindow(save, mind, renderer, saveFn); err != nil {
			fmt.Fprintln(os.Stderr, "window exited:", err)
		}
	}

	save.LastSeen = time.Now()
	if err := backup.Save(save); err != nil {
		fmt.Fprintln(os.Stderr, "local save failed:", err)
	} else {
		fmt.Println("\nLocal save written.")
	}

	maybeBackup(cfg, save)
}

func loadOrCreate(cfg backup.Config, forceHatch bool, opts pet.BirthOptions) *pet.SaveData {
	if !forceHatch {
		if save, err := backup.Load(); err == nil && save != nil {
			fmt.Println("loaded local save:", save.Identity.Name)
			return save
		}
		if cfg.GitHub.Enabled && cfg.GitHub.Token != "" {
			fmt.Println("no local save, attempting GitHub restore...")
			if save, err := backup.Restore(cfg.GitHub); err == nil && save != nil {
				fmt.Println("GitHub restore succeeded! pet revived:", save.Identity.Name)
				_ = backup.Save(save)
				return save
			} else if err != nil {
				fmt.Fprintln(os.Stderr, "GitHub restore failed:", err)
			}
		}
	}
	fmt.Println("hatching a new pet...")
	save := pet.Hatch(opts, time.Now().UnixNano())
	printBirthInfo(save)
	return save
}

func maybeBackup(cfg backup.Config, save *pet.SaveData) {
	if !cfg.GitHub.Enabled {
		return
	}
	if !backup.ShouldBackup(cfg.LastBackup) {
		fmt.Println("less than 24h since last GitHub backup, skipping.")
		return
	}
	fmt.Println("backing up save to GitHub private repo...")
	if err := backup.Backup(cfg.GitHub, save); err != nil {
		fmt.Fprintln(os.Stderr, "GitHub backup failed (will retry next launch):", err)
		return
	}
	cfg.LastBackup = time.Now()
	_ = backup.SaveConfig(cfg)
	fmt.Println("GitHub backup succeeded — commit history is your pet's growth diary.")
}

func printBirthInfo(s *pet.SaveData) {
	fmt.Printf("  name: %s | gender: %s (%s) | faction: %s\n",
		s.Identity.Name, s.Identity.Gender, s.Identity.Pronoun, s.Faction.Alignment)
	fmt.Printf("  personality: kind=%.2f stable=%.2f sincere=%.2f loyal=%.2f empathy=%.2f energy=%.2f gluttony=%.2f\n",
		s.Personality.Kindness, s.Personality.Stability, s.Personality.Sincerity,
		s.Personality.Loyalty, s.Personality.Empathy, s.Personality.Energy, s.Personality.Gluttony)
	fmt.Print("  quirks: ")
	for _, q := range s.Quirks {
		name := locale.T("quirk_" + q.ID)
		fmt.Printf("[%s] ", name)
	}
	fmt.Println()
}
