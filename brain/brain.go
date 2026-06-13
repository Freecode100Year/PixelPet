package brain

import "pixelpet/pet"

// ============================================================================
// Brain —— 宠物"说什么话"的抽象层。
//
// 设计铁律:性格向量是【唯一真相源】。
//   动作、台词库、LLM 提示词三者都从同一组七轴性格派生,
//   所以无论用哪种 Brain,这只宠物的脾气都是一致的、可识别的"它自己"。
//
// 三档实现,运行时可切换:
//   RuleBrain  —— 默认。内置分性格语气台词库。零依赖、零成本、断网可用。
//   LLMBrain   —— 可选。把性格向量塞进 system prompt,云端或本地 Ollama。
//   (降级)    —— LLM 失败时静默回退 RuleBrain,性格不变,游戏循环永不阻塞。
//
// 核心原则:LLM 只是"灵魂调味料",不碰核心逻辑。宠物本体永远是纯状态机。
// ============================================================================

// Context 是说话时的全部输入。刻意保持精简(LLM 模式下 token 才省)。
type Context struct {
	Save      *pet.SaveData // 完整存档(性格/阵营/状态/怪癖)
	Trigger   string        // 触发场景:见 Trigger* 常量
	Reaction  string        // 互动结果的反应类型(来自 InteractionResult)
	OfflineMsg string       // 离线结算的"告状"(若有)
	Hour      int           // 当前小时(0-23),用于时间感知台词
}

// 说话触发场景 —— 不是每帧调用,只在这些时机说话。
const (
	TriggerClicked    = "clicked"     // 玩家点击宠物
	TriggerStateShift = "state_shift" // 进化/生病等状态跃迁
	TriggerIdleTalk   = "idle_talk"   // 每天一两句自言自语(限频)
	TriggerGreeting   = "greeting"    // 启动/久别重逢打招呼
	TriggerRefuse     = "refuse"      // 拒绝互动时的台词
	TriggerHungry     = "hungry"      // 状态告急
)

type Brain interface {
	// Speak 返回一句符合当前性格与情境的话。必须快速返回、永不 panic。
	Speak(ctx Context) string
	// Name 返回实现名,用于设置界面与日志。
	Name() string
}

// ----------------------------------------------------------------------------
// 性格 -> 语气标签:把七轴向量翻译成一个主导语气,供台词库选择 / LLM 描述。
// 这个函数是 RuleBrain 和 LLMBrain 共用的"性格一致性"保证。
// ----------------------------------------------------------------------------

// ToneTag 根据性格 + 阵营得出主导语气标签。
func ToneTag(p pet.Personality, f pet.Faction) string {
	// 阵营是语气的第一层底色
	demonish := f.Alignment == pet.FactionDemon

	switch {
	case p.Kindness > 0.6 && p.Empathy > 0.6:
		if demonish {
			return "softie_demon" // 反差萌:恶魔皮,温柔心
		}
		return "gentle" // 温柔治愈
	case p.Stability < 0.35:
		return "moody" // 喜怒无常、爱闹脾气
	case p.Loyalty < 0.35:
		return "aloof" // 高冷傲娇
	case p.Energy > 0.65:
		if demonish {
			return "mischievous" // 活泼+腹黑 = 调皮捣蛋
		}
		return "bubbly" // 活泼开朗
	case p.Sincerity < 0.4:
		return "sly" // 爱耍小心机
	default:
		if demonish {
			return "cheeky" // 默认恶魔:俏皮
		}
		return "sweet" // 默认天使:乖巧
	}
}

// PersonaDescription 把性格向量翻译成自然语言人设(LLMBrain 喂给 system prompt)。
func PersonaDescription(s *pet.SaveData) string {
	p := s.Personality
	desc := "你是一只数字生命体电子宠物。"
	desc += axis("善良体贴", "自私任性", p.Kindness)
	desc += axis("情绪稳定", "喜怒无常", p.Stability)
	desc += axis("真诚直率", "爱耍小心机", p.Sincerity)
	desc += axis("黏人忠诚", "高冷独立", p.Loyalty)
	desc += axis("善解人意", "没什么眼色", p.Empathy)
	desc += axis("活泼好动", "安静慵懒", p.Energy)
	desc += axis("贪吃", "挑食", p.Gluttony)

	if s.Faction.Alignment == pet.FactionAngel {
		desc += "你属于天使阵营,说话温柔。"
	} else if s.Faction.Alignment == pet.FactionDemon {
		desc += "你属于恶魔阵营,说话俏皮腹黑但不恶毒。"
	}
	for _, q := range s.Quirks {
		desc += "你有个特点:" + q.Name + "。"
	}
	return desc
}

func axis(high, low string, v float64) string {
	switch {
	case v > 0.66:
		return high + "、"
	case v < 0.33:
		return low + "、"
	default:
		return ""
	}
}
