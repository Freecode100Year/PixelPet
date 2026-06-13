package main

import (
	"pixelpet/brain"
	"pixelpet/pet"
	"pixelpet/render"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// ============================================================================
// 无图形演示循环 —— 在没有 Ebitengine 的情况下验证所有系统协同工作。
//
// 接入引擎后,这个函数被 render.RunWindow 取代:相同的 tick 逻辑跑在
// Ebitengine 的 Update() 里,Draw() 调用 renderer.Draw 到透明置顶小窗。
// 此处保留为可运行的"心跳",证明骨架是活的而非一堆死代码。
// ============================================================================

func runHeadlessDemo(save *pet.SaveData, mind brain.Brain, renderer render.Renderer, ticks int, start time.Time) {
	fmt.Println("──────── 无图形演示循环开始 ────────")
	fmt.Println("(真实版此处为透明置顶小窗 + Ebitengine 游戏循环)")

	behavior := pet.NewBehavior(start.UnixNano())
	limiter := pet.NewProactiveLimiter(3)
	rng := rand.New(rand.NewSource(start.UnixNano()))

	// 模拟:每个 tick 代表一段时间流逝(演示用 30 分钟/tick 以便看到状态变化)
	tickSpan := 30 * time.Minute

	for i := 0; i < ticks; i++ {
		// 推进状态衰减
		save.Stats.Tick(tickSpan, save.Personality, save.Faction)
		save.Faction.ApplyTransition(tickSpan)

		// 模拟当前小时(演示从启动小时往后推)
		hour := (start.Hour() + i) % 24
		userIdle := i%3 == 0 // 模拟用户偶尔离开

		// 推进行为状态机
		switched := behavior.Update(&save.Stats, false, userIdle, hour, save.Personality)

		// 行为切换或状态告急时,宠物可能说话(限频)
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

		// 构造渲染状态并"绘制"(ASCII 模式会真的画出来)
		phase := float64(i%4) / 4.0
		anim := render.BuildAnimState(save, behavior.Current, behavior.Facing, phase, bubble)

		fmt.Printf("\n[tick %d | %02d:00 | %s] 饥饿%.0f 心情%.0f 健康%.0f 清洁%.0f 精力%.0f 亲密%.0f\n",
			i+1, hour, behavior.Current,
			save.Stats.Hunger, save.Stats.Mood, save.Stats.Health,
			save.Stats.Cleanline, save.Stats.Energy, save.Stats.Intimacy)

		// ASCII 渲染器能直接输出可视化;其它模式打印变换参数证明动画系统在跑
		if ar, ok := renderer.(*render.ASCIIRenderer); ok {
			fmt.Print(indent(ar.RenderToString(anim)))
		} else {
			t := render.ComputeTransform(anim)
			fmt.Printf("    [程序化动画] offsetY=%.2f scaleX=%.2f scaleY=%.2f rot=%.2f\n",
				t.OffsetY, t.ScaleX, t.ScaleY, t.Rotation)
		}
		if bubble != "" {
			fmt.Printf("    💬 %s\n", bubble)
		}

		if !save.Stats.Alive {
			fmt.Printf("\n  💀 %s 离开了…… (享年 %d 天)\n", save.Identity.Name, save.Stats.AgeDays)
			save.Graveyard = append(save.Graveyard, pet.Tombstone{
				Name: save.Identity.Name, AgeDays: save.Stats.AgeDays,
				Faction: save.Faction.Alignment, DiedAt: time.Now(),
				Epitaph: "一只被深爱过的数字生命。",
			})
			break
		}
	}
	fmt.Println("\n──────── 演示循环结束 ────────")
}

func indent(s string) string {
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = "    " + lines[i]
	}
	return strings.Join(lines, "\n") + "\n"
}
