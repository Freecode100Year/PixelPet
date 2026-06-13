package pet

// ============================================================================
// 性格漂移 —— "外衣随你换,内核要养"的核心实现。
//
// 设计铁律(贯穿整个项目):
//   性格是出生定死的种子,只能通过【长期养育的累积效应】缓慢漂移,
//   绝不能被用户一句话/一个设置直接改写。
//
// 否则宠物就退化成"你想要它是谁它就是谁"的谄媚工具,失去稳定自我,
// 也就失去了一切关于"通人性"的设计前提。
//
// 漂移极慢:每次养育互动只推动微小一步,要日积月累几十次才看得出变化。
// 这样宠物始终是"可识别的它自己",但你的养育方式会在很久之后留下印记。
// ============================================================================

// 每次互动的漂移步长 —— 刻意调得极小。
const driftStep = 0.003

// DriftFromCare 根据一次养育行为,让性格朝对应方向漂移一丁点。
// action 是 interaction.go 里定义的互动类型。
func (p *Personality) DriftFromCare(action string, f Faction) {
	switch action {
	case ActionFeed:
		// 按时喂养 -> 更有安全感 -> 情绪更稳、更黏人
		nudge(&p.Stability, +driftStep)
		nudge(&p.Loyalty, +driftStep)
	case ActionPlay:
		// 常陪玩 -> 更活泼(Mood 的即时提升在 interaction.go 的 handlePlay 里)
		nudge(&p.Energy, +driftStep)
	case ActionClean:
		// 常清理 -> 对环境敏感度提升(体现在更易满足)
		nudge(&p.Sincerity, +driftStep*0.5)
	case ActionHeal:
		// 生病时照顾 -> 强烈提升忠诚与同理(它记得你在它最弱时没放弃)
		nudge(&p.Loyalty, +driftStep*2)
		nudge(&p.Empathy, +driftStep)
	case ActionComfort:
		// 主动安慰 -> 同理心被"以心传心"强化
		nudge(&p.Empathy, +driftStep*1.5)
		nudge(&p.Kindness, +driftStep)
	case ActionNeglect:
		// 长期冷落 -> 善良/忠诚/稳定退化,变得自私易怒
		nudge(&p.Kindness, -driftStep*1.5)
		nudge(&p.Loyalty, -driftStep*1.5)
		nudge(&p.Stability, -driftStep)
	}

	// --- 阵营对漂移方向的长期牵引 ---
	// 这是"本性与教化的张力"的机制实现:
	// 选了天使阵营,会持续朝善良/同理微微牵引;恶魔阵营则相反。
	// 但牵引极弱,且只有"养育行为发生时"才生效 —— 不养就不会变。
	switch f.Alignment {
	case FactionAngel:
		nudge(&p.Kindness, +driftStep*0.3)
		nudge(&p.Empathy, +driftStep*0.3)
	case FactionDemon:
		nudge(&p.Kindness, -driftStep*0.3)
		nudge(&p.Sincerity, -driftStep*0.3) // 更爱耍小心机(贱萌)
	}
}

// nudge 安全地推动一个性格轴,夹在 [0,1]。
func nudge(v *float64, delta float64) {
	*v += delta
	if *v > 1.0 {
		*v = 1.0
	}
	if *v < 0.0 {
		*v = 0.0
	}
}

// ----------------------------------------------------------------------------
// 性格 -> 进化形态的判定
// ----------------------------------------------------------------------------

// EvolutionForm 综合【本性 × 阵营 × 养育结果】决定进化形态。
// 这是三系统交汇点:性格向量、阵营、亲密度共同决定宠物长成什么样。
func (s *SaveData) EvolutionForm() string {
	p := s.Personality
	switch s.Faction.Alignment {
	case FactionChaos:
		return "chaos_form" // 横跳彩蛋:半天使半恶魔

	case FactionAngel:
		if p.Kindness > 0.6 && p.Empathy > 0.6 && s.Stats.Intimacy > 60 {
			return "seraph_form" // 高阶天使:善良+同理+高亲密
		}
		if p.Kindness < 0.4 {
			return "fallen_angel_form" // 别扭天使:本性不善,教化勉强
		}
		return "angel_form"

	case FactionDemon:
		if p.Sincerity < 0.4 && p.Energy > 0.6 {
			return "imp_form" // 活泼小恶魔:爱搞破坏但贱萌
		}
		if p.Kindness > 0.6 {
			return "softie_demon_form" // 反差萌:恶魔阵营却心善
		}
		return "demon_form"
	}
	return "default_form"
}
