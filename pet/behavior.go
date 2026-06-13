package pet

import (
	"math/rand"
	"time"
)

// ============================================================================
// 行为状态机 —— 宠物"在做什么"。
//
// 这是"自主+不完美"和"感知真实世界"的载体:
//   - 你不理它,它也在过自己的日子:走动、发呆、追光标、自己玩。
//   - 时间感知:深夜提醒你睡觉,早上打招呼。
//   - 键盘空闲检测(三平台系统 API,见 CLAUDE.md):你离开它趴下睡,你回来它抬头。
//   - 反应延迟随机化:秒回是机器,迟疑 200~600ms 才像在"想"。
// ============================================================================

const (
	BehaviorIdle  = "idle"
	BehaviorWalk  = "walk"
	BehaviorDrag  = "drag"  // 被鼠标拎起
	BehaviorFall  = "fall"  // 松手后自由落体
	BehaviorSleep = "sleep"
	BehaviorSick  = "sick"
	BehaviorEat   = "eat"
	BehaviorChase = "chase" // 追光标
)

// Behavior 管理宠物的自主行为切换。
type Behavior struct {
	Current   string
	Facing    int
	since     time.Time
	nextSwitch time.Time
	rng       *rand.Rand
}

func NewBehavior(seed int64) *Behavior {
	return &Behavior{
		Current:    BehaviorIdle,
		Facing:     1,
		since:      time.Now(),
		nextSwitch: time.Now().Add(2 * time.Second),
		rng:        rand.New(rand.NewSource(seed)),
	}
}

// Update 推进自主行为。传入当前状态、是否正被拖拽、用户是否空闲、当前小时。
// 返回是否发生了行为切换(切换时可触发台词)。
func (b *Behavior) Update(s *Stats, dragging bool, userIdle bool, hour int, p Personality) bool {
	now := time.Now()

	// --- 最高优先级:被拖拽 ---
	if dragging {
		return b.set(BehaviorDrag)
	}

	// --- 健康危急:生病姿态压倒一切自主行为 ---
	if s.Health < 30 {
		return b.set(BehaviorSick)
	}

	// --- 时间 + 空闲感知:深夜且用户离开 -> 睡觉 ---
	// 夜猫子性格的宠物深夜反而精神(怪癖在 interaction 层体现拒绝睡觉)
	if userIdle && (hour >= 23 || hour < 6) && p.Energy < 0.7 {
		return b.set(BehaviorSleep)
	}
	// 太累就睡
	if s.Energy < 15 {
		return b.set(BehaviorSleep)
	}

	// --- 用户空闲但非深夜:活泼的宠物会自己玩/追光标 ---
	if userIdle && p.Energy > 0.6 && b.rng.Float64() < 0.3 {
		return b.set(BehaviorChase)
	}

	// --- 常规:到点了就在 idle / walk 间随机切换,营造"自己过日子" ---
	if now.After(b.nextSwitch) {
		b.scheduleNext()
		// 活泼的宠物走得多,慵懒的发呆多
		walkProb := 0.3 + 0.4*p.Energy
		if b.rng.Float64() < walkProb {
			b.Facing = pickFacing(b.rng)
			return b.set(BehaviorWalk)
		}
		return b.set(BehaviorIdle)
	}
	return false
}

func (b *Behavior) set(state string) bool {
	if b.Current == state {
		return false
	}
	b.Current = state
	b.since = time.Now()
	return true
}

func (b *Behavior) scheduleNext() {
	// 每个行为持续 2~6 秒,随机化避免机械感
	dur := time.Duration(2000+b.rng.Intn(4000)) * time.Millisecond
	b.nextSwitch = time.Now().Add(dur)
}

func pickFacing(rng *rand.Rand) int {
	if rng.Float64() < 0.5 {
		return -1
	}
	return 1
}

// ReactionDelay 返回一个随机反应延迟 —— 迟疑一下才像在"想"。
func ReactionDelay(rng *rand.Rand) time.Duration {
	return time.Duration(200+rng.Intn(400)) * time.Millisecond
}

// ----------------------------------------------------------------------------
// 主动行为限频 —— 一天最多主动找你两三次,过度活跃是桌面宠物被卸载的头号原因。
// ----------------------------------------------------------------------------

type ProactiveLimiter struct {
	maxPerDay int
	today     []time.Time
}

func NewProactiveLimiter(maxPerDay int) *ProactiveLimiter {
	return &ProactiveLimiter{maxPerDay: maxPerDay}
}

// Allow 判断现在是否允许一次主动打扰(自言自语/主动安慰等)。
func (l *ProactiveLimiter) Allow() bool {
	now := time.Now()
	// 清理 24h 前的记录
	cutoff := now.Add(-24 * time.Hour)
	kept := l.today[:0]
	for _, t := range l.today {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	l.today = kept
	if len(l.today) >= l.maxPerDay {
		return false
	}
	l.today = append(l.today, now)
	return true
}
