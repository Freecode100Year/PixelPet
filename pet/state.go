package pet

import (
	"math"
	"time"
)

// ============================================================================
// 状态衰减 + 离线结算 —— 这是经典电子宠物的灵魂。
//
// 关机三天回来,宠物会饿、会病、满地便便 —— 和真机一模一样。
// 一个断网就死、关机就静止的宠物是没有生命感的。
// ============================================================================

// 每分钟衰减速率(满值 100 的前提下)。已校准:正常每天照顾 3 次可健康存活,
// 离线一两天回来是"饿了脏了闹脾气"而非死亡,但长期(约一周+)彻底忽视仍会死。
// 校准依据见 pet/state_test.go 的 TestCalibration_* 断言。
const (
	hungerDecayPerMin    = 100.0 / (24 * 60) // 约 24 小时从饱到饿
	moodDecayPerMin      = 100.0 / (20 * 60)
	cleanDecayPerMin     = 100.0 / (30 * 60)
	energyDecayPerMin    = 100.0 / (28 * 60)
	intimacyDecayPerDay  = 3.0                // 亲密度按天掉,冷落代价
	poopIntervalMinutes  = 180.0              // 平均多久拉一次
)

// Tick 推进实时状态。dt 为距上次 tick 的真实时长。
// 游戏运行中每帧/每秒调用(dt 小),离线结算时一次性传入大 dt。
//
// 关键:大 dt 会被切成小步长迭代。否则单次线性应用会把"最终低值"误当成
// "全程都这么低"来积分健康压力,导致离线一两天就被错误饿死。
func (s *Stats) Tick(dt time.Duration, p Personality, f Faction) {
	if !s.Alive {
		return
	}
	const maxStep = 30 * time.Minute // 每步最多 30 分钟,保证健康压力积分精度
	remaining := dt
	for remaining > 0 && s.Alive {
		step := remaining
		if step > maxStep {
			step = maxStep
		}
		s.tickStep(step, p, f)
		remaining -= step
	}
}

// tickStep 推进一个【小步长】的状态衰减。假设 dt 较小(<=30min),
// 在此区间内各状态近似恒定,健康压力积分才准确。
func (s *Stats) tickStep(dt time.Duration, p Personality, f Faction) {
	mins := dt.Minutes()

	// --- 基础衰减,受性格调制 ---
	// 贪吃的宠物饿得快;活泼的精力消耗快;情绪稳定的心情掉得慢。
	s.Hunger -= hungerDecayPerMin * mins * (0.7 + 0.6*p.Gluttony)
	s.Energy -= energyDecayPerMin * mins * (0.7 + 0.6*p.Energy)
	s.Mood -= moodDecayPerMin * mins * (1.3 - 0.6*p.Stability)
	s.Cleanline -= cleanDecayPerMin * mins

	// 先夹值,确保健康压力基于真实的 [0,100] 区间值,而非负的瞬时值
	clampAll(s)

	// --- 便便累积,拉低清洁度 ---
	newPoop := int(mins / poopIntervalMinutes)
	if newPoop > 0 {
		s.PoopCount += newPoop
		s.Cleanline -= float64(newPoop) * 8
		clampAll(s)
	}

	// --- 健康:由其他状态长期不良诱发 ---
	// 饿着、脏着、太累 -> 掉血。照顾好了会较快恢复。
	// 校准平衡点(见 state_test.go):
	//   - 忙人漏 1~2 天:饿了脏了闹脾气,但健康仍高,不会死
	//   - 彻底抛弃约一周:稳态掉血累积致死,死亡威胁真实存在
	//   - 正常每天照顾几次:状态常被补满,几乎不触发压力,健康稳定
	healthPressure := 0.0
	if s.Hunger < 15 {
		healthPressure += (15 - s.Hunger) * 0.025
	}
	if s.Cleanline < 15 {
		healthPressure += (15 - s.Cleanline) * 0.018
	}
	if s.Energy < 10 {
		healthPressure += (10 - s.Energy) * 0.012
	}
	if healthPressure > 0 {
		s.Health -= healthPressure * mins / 60
	} else if s.Hunger > 40 && s.Cleanline > 40 {
		s.Health += 2.0 * mins / 60 // 状态良好时恢复(比衰减快,奖励好好照顾)
	}

	// --- 亲密度慢变量:长期没互动会缓慢流失 ---
	s.Intimacy -= intimacyDecayPerDay * (mins / (24 * 60))

	clampAll(s)

	// --- 死亡判定:健康归零,不可逆 ---
	if s.Health <= 0 {
		s.Health = 0
		s.Alive = false
	}
}

// SettleOffline 离线结算:启动时按真实流逝时间补算。
// 返回一段人类可读的"你不在时发生了什么",供宠物回来时"告状"。
func (s *Stats) SettleOffline(lastSeen time.Time, now time.Time, p Personality, f Faction) string {
	gap := now.Sub(lastSeen)
	if gap < time.Minute {
		return ""
	}

	beforeHealth := s.Health
	beforePoop := s.PoopCount
	wasAlive := s.Alive

	// 年龄增长
	s.AgeDays += int(gap.Hours() / 24)

	s.Tick(gap, p, f)

	// 生成"告状"文本(具体引用真实流逝,这种细节最通人性)
	hours := int(gap.Hours())
	switch {
	case wasAlive && !s.Alive:
		return "……你回来得太晚了。"
	case hours >= 48:
		return "你走了好久好久,我以为你不要我了。"
	case s.PoopCount > beforePoop+2:
		return "你不在的时候我拉了好多便便,快来清理啦!"
	case beforeHealth-s.Health > 20:
		return "你不在的时候我有点不舒服……"
	case hours >= 8:
		return "终于回来啦!想你了。"
	default:
		return ""
	}
}

// ApplyTransition 推进阵营转化进度。切换阵营后,形态/台词渐变而非瞬变。
func (f *Faction) ApplyTransition(dt time.Duration) {
	if f.Transition >= 1.0 {
		return
	}
	// 约 3 天完成转化
	f.Transition += dt.Hours() / (3 * 24)
	if f.Transition > 1.0 {
		f.Transition = 1.0
	}
}

// Switch 切换阵营,重置转化进度,累计横跳次数。
func (f *Faction) Switch(to string) {
	if f.Alignment == to {
		return
	}
	f.Alignment = to
	f.Transition = 0.0
	f.SwitchCount++
	// 反复横跳解锁混沌形态彩蛋
	if f.SwitchCount >= 6 {
		f.Alignment = FactionChaos
		f.Transition = 0.0
	}
}

func clampAll(s *Stats) {
	s.Hunger = clamp(s.Hunger)
	s.Mood = clamp(s.Mood)
	s.Cleanline = clamp(s.Cleanline)
	s.Health = clamp(s.Health)
	s.Energy = clamp(s.Energy)
	s.Intimacy = clamp(s.Intimacy)
	if s.PoopCount < 0 {
		s.PoopCount = 0
	}
}

func clamp(v float64) float64 {
	return math.Max(0, math.Min(100, v))
}

// LifeStage 根据年龄返回生命周期阶段(影响外形与可交互内容)。
func (s *Stats) LifeStage() string {
	switch {
	case s.AgeDays < 1:
		return "egg" // 蛋
	case s.AgeDays < 4:
		return "baby" // 幼体
	case s.AgeDays < 14:
		return "child" // 成长期
	default:
		return "adult" // 成体
	}
}
