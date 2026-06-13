package main

import (
	"pixelpet/backup"
	"pixelpet/brain"
	"pixelpet/editor"
	"pixelpet/pet"
	"pixelpet/render"
	"flag"
	"fmt"
	"os"
	"time"
)

// ============================================================================
// 桌面电子宠物 —— 主入口。
//
// 启动流程:
//   1. 加载配置(config.json)。
//   2. 加载本地存档。没有 -> 尝试从 GitHub 恢复 -> 还没有 -> 孵化新宠物。
//   3. 离线结算:按真实流逝时间补算状态,宠物"告状"。
//   4. 进入游戏循环(本骨架为无图形版,接 Ebitengine 后换 render.RunWindow)。
//   5. 每日检查是否该备份到 GitHub。
//
// 本文件刻意把"游戏逻辑"与"窗口"解耦:逻辑可无图形运行与测试,
// 接入引擎只需在 render 包实现 RunWindow 并在此调用。
// ============================================================================

func main() {
	var (
		hatchFlag    = flag.Bool("hatch", false, "强制孵化新宠物(覆盖现有存档前会提示)")
		factionFlag  = flag.String("faction", "angel", "初始阵营: angel | demon")
		nameFlag     = flag.String("name", "", "宠物名字")
		spriteFlag   = flag.String("sprite", "pixel", "外形: pixel | ascii | custom")
		customFlag   = flag.String("custom", "", "自定义图路径(--sprite=custom 时)")
		ticksFlag    = flag.Int("ticks", 5, "无图形演示:模拟多少个 tick 后退出")
		headlessFlag = flag.Bool("headless", false, "无图形演示模式(不打开窗口)")
		editorFlag   = flag.Bool("editor", false, "启动像素编辑器(浏览器中画宠物)")
	)
	flag.Parse()

	if *editorFlag {
		if err := editor.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "编辑器退出:", err)
		}
		return
	}

	cfg, err := backup.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "配置加载警告:", err)
	}

	save := loadOrCreate(cfg, *hatchFlag, pet.BirthOptions{
		Name:             *nameFlag,
		InitialFaction:   *factionFlag,
		SpriteMode:       *spriteFlag,
		CustomSpritePath: *customFlag,
	})

	// --- 离线结算 ---
	now := time.Now()
	offlineMsg := save.Stats.SettleOffline(save.LastSeen, now, save.Personality, save.Faction)
	save.Faction.ApplyTransition(now.Sub(save.LastSeen))

	// --- 初始化大脑(LLM 可选,默认 RuleBrain)---
	seed := now.UnixNano()
	rule := brain.NewRuleBrain(seed)
	var mind brain.Brain = rule
	if cfg.LLM != nil && cfg.LLM.BaseURL != "" {
		mind = brain.NewLLMBrain(*cfg.LLM, rule) // 失败自动回退 rule
		fmt.Println("对话引擎:", mind.Name())
	} else {
		fmt.Println("对话引擎: RuleBrain(默认,离线可用)")
	}

	// --- 渲染器(按存档外形选择)---
	renderer := render.NewRenderer(save.Sprite)
	fmt.Printf("渲染模式: %s | 生命阶段: %s | 进化形态: %s\n",
		renderer.Mode(), save.Stats.LifeStage(), save.EvolutionForm())

	// --- 久别重逢台词(死亡时跳过正常问候)---
	if save.Stats.Alive {
		greeting := mind.Speak(brain.Context{
			Save: save, Trigger: brain.TriggerGreeting,
			OfflineMsg: offlineMsg, Hour: now.Hour(),
		})
		fmt.Printf("\n【%s】%s\n\n", save.Identity.Name, greeting)
	} else {
		fmt.Printf("\n【%s】已经离开了…… (享年 %d 天)\n\n", save.Identity.Name, save.Stats.AgeDays)
	}

	// --- 运行循环 ---
	if *headlessFlag || *spriteFlag == "ascii" {
		runHeadlessDemo(save, mind, renderer, *ticksFlag, now)
	} else {
		saveFn := func(s *pet.SaveData) {
			_ = backup.Save(s)
		}
		if err := render.RunWindow(save, mind, renderer, saveFn); err != nil {
			fmt.Fprintln(os.Stderr, "窗口退出:", err)
		}
	}

	// --- 退出:记录 last_seen + 本地存档 + 视情况备份 ---
	save.LastSeen = time.Now()
	if err := backup.Save(save); err != nil {
		fmt.Fprintln(os.Stderr, "本地存档失败:", err)
	} else {
		fmt.Println("\n本地存档已保存。")
	}

	maybeBackup(cfg, save)
}

// loadOrCreate 实现"加载 -> GitHub 恢复 -> 孵化"的三级回退。
func loadOrCreate(cfg backup.Config, forceHatch bool, opts pet.BirthOptions) *pet.SaveData {
	if !forceHatch {
		if save, err := backup.Load(); err == nil && save != nil {
			fmt.Println("已加载本地存档:", save.Identity.Name)
			return save
		}
		// 本地无存档,尝试从 GitHub 恢复(换电脑复活流程)
		if cfg.GitHub.Enabled && cfg.GitHub.Token != "" {
			fmt.Println("本地无存档,尝试从 GitHub 恢复……")
			if save, err := backup.Restore(cfg.GitHub); err == nil && save != nil {
				fmt.Println("从 GitHub 恢复成功!宠物复活:", save.Identity.Name)
				_ = backup.Save(save)
				return save
			} else if err != nil {
				fmt.Fprintln(os.Stderr, "GitHub 恢复失败:", err)
			}
		}
	}
	// 孵化新宠物
	fmt.Println("孵化一只新宠物……")
	save := pet.Hatch(opts, time.Now().UnixNano())
	printBirthInfo(save)
	return save
}

// maybeBackup 距上次满 24h 才备份,异步执行不阻塞退出。
func maybeBackup(cfg backup.Config, save *pet.SaveData) {
	if !cfg.GitHub.Enabled {
		return
	}
	if !backup.ShouldBackup(cfg.LastBackup) {
		fmt.Println("距上次 GitHub 备份不足 24 小时,跳过。")
		return
	}
	fmt.Println("正在备份存档到 GitHub 私有仓库……")
	// 这里同步等待以便演示看到结果;主程序中可用 BackupAsync。
	if err := backup.Backup(cfg.GitHub, save); err != nil {
		fmt.Fprintln(os.Stderr, "GitHub 备份失败(下次启动重试):", err)
		return
	}
	cfg.LastBackup = time.Now()
	_ = backup.SaveConfig(cfg)
	fmt.Println("GitHub 备份成功 —— 提交历史就是这只宠物的成长日记。")
}

func printBirthInfo(s *pet.SaveData) {
	fmt.Printf("  名字: %s | 性别: %s (%s) | 阵营: %s\n",
		s.Identity.Name, s.Identity.Gender, s.Identity.Pronoun, s.Faction.Alignment)
	fmt.Printf("  本性七轴: 善良%.2f 稳定%.2f 真诚%.2f 忠诚%.2f 同理%.2f 活泼%.2f 贪吃%.2f\n",
		s.Personality.Kindness, s.Personality.Stability, s.Personality.Sincerity,
		s.Personality.Loyalty, s.Personality.Empathy, s.Personality.Energy, s.Personality.Gluttony)
	fmt.Print("  怪癖: ")
	for _, q := range s.Quirks {
		fmt.Printf("[%s] ", q.Name)
	}
	fmt.Println()
}
