package pet

// ============================================================================
// 交互系统 —— 玩家与宠物的互动。
//
// 关键设计:宠物会【拒绝】你。
// 百分百服从的是工具,不是宠物。心情差时不吃饭、装睡、闹脾气 ——
// 这种"不完美的自主"恰恰是生命感的来源。拒绝由性格 + 状态 + 怪癖共同决定。
// ============================================================================

const (
	ActionFeed    = "feed"
	ActionSnack   = "snack"
	ActionPlay    = "play"
	ActionClean   = "clean"
	ActionSleep   = "sleep"
	ActionHeal    = "heal"
	ActionComfort = "comfort" // 主动安慰(同理心高的宠物会在你低落时主动发起)
	ActionNeglect = "neglect" // 非主动行为,由系统在长期无互动时记账
)

// InteractionResult 一次互动的结果。
type InteractionResult struct {
	Accepted bool   // 宠物是否接受
	Reaction string // 反应类型,供动画与台词系统使用("happy"/"refuse"/"sick"...)
	Message  string // 可选的具体文本提示
}

// Interact 执行一次互动。会修改 Stats,触发性格漂移,并返回结果。
func (s *SaveData) Interact(action string, foodID string) InteractionResult {
	if !s.Stats.Alive {
		return InteractionResult{Accepted: false, Reaction: "dead", Message: "……"}
	}

	switch action {
	case ActionFeed, ActionSnack:
		return s.handleFeed(action, foodID)
	case ActionPlay:
		return s.handlePlay()
	case ActionClean:
		return s.handleClean()
	case ActionSleep:
		return s.handleSleep()
	case ActionHeal:
		return s.handleHeal()
	case ActionComfort:
		return s.handleComfort()
	}
	return InteractionResult{Accepted: false, Reaction: "confused"}
}

func (s *SaveData) handleFeed(action, foodID string) InteractionResult {
	p := s.Personality

	// 挑食怪癖 + 低贪吃:可能拒绝特定食物
	if s.HasQuirk("picky_eater") && foodID == "veggie" && p.Gluttony < 0.5 {
		return InteractionResult{Accepted: false, Reaction: "refuse",
			Message: "才不要吃这个!"}
	}
	// 已经很饱 + 不贪吃:拒绝
	if s.Stats.Hunger > 85 && p.Gluttony < 0.4 {
		return InteractionResult{Accepted: false, Reaction: "refuse",
			Message: "吃不下了啦~"}
	}

	gain := 25.0
	if action == ActionSnack {
		gain = 10.0
		s.Stats.Mood += 5
	} else {
		switch foodID {
		case "meat":
			gain = 30.0
		case "veggie":
			gain = 20.0
			s.Stats.Health += 3
		case "sweet":
			gain = 15.0
			s.Stats.Mood += 8
		}
	}
	if s.HasQuirk("food_hoarder") {
		gain *= 0.8 // 藏起来一部分
	}
	s.Stats.Hunger += gain
	s.Stats.Mood += 3
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionFeed, s.Faction)

	return InteractionResult{Accepted: true, Reaction: "happy"}
}

func (s *SaveData) handlePlay() InteractionResult {
	p := s.Personality

	// 太累 + 低活力:不想玩
	if s.Stats.Energy < 20 && p.Energy < 0.5 {
		return InteractionResult{Accepted: false, Reaction: "tired",
			Message: "好累……不想动。"}
	}
	// 高冷(低忠诚低活力)有概率装作没兴趣 —— 但这里用确定性近似
	if p.Loyalty < 0.3 && p.Energy < 0.3 && s.Stats.Mood > 40 {
		return InteractionResult{Accepted: false, Reaction: "aloof",
			Message: "……（懒得理你）"}
	}

	s.Stats.Mood += 15
	s.Stats.Energy -= 10
	s.Stats.Intimacy += 1.5 // 陪玩提升亲密度
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionPlay, s.Faction)

	return InteractionResult{Accepted: true, Reaction: "playful"}
}

func (s *SaveData) handleClean() InteractionResult {
	if s.Stats.PoopCount == 0 && s.Stats.Cleanline > 80 {
		return InteractionResult{Accepted: true, Reaction: "neutral",
			Message: "已经很干净啦。"}
	}
	s.Stats.PoopCount = 0
	s.Stats.Cleanline = 100
	s.Stats.Mood += 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionClean, s.Faction)
	return InteractionResult{Accepted: true, Reaction: "relieved"}
}

func (s *SaveData) handleSleep() InteractionResult {
	// 夜猫子怪癖:深夜不肯睡(实际应结合系统时间,这里给出钩子)
	if s.HasQuirk("night_owl") {
		return InteractionResult{Accepted: false, Reaction: "awake",
			Message: "现在还不困嘛!"}
	}
	s.Stats.Energy = 100
	s.Stats.Mood += 5
	clampAll(&s.Stats)
	return InteractionResult{Accepted: true, Reaction: "sleepy"}
}

func (s *SaveData) handleHeal() InteractionResult {
	if s.Stats.Health > 80 {
		return InteractionResult{Accepted: true, Reaction: "neutral",
			Message: "我很健康呀。"}
	}
	s.Stats.Health += 30
	s.Stats.Mood -= 5 // 打针不开心,但有必要
	clampAll(&s.Stats)
	// 生病时被照顾 -> 强烈提升忠诚(它记得你没放弃它)
	s.Personality.DriftFromCare(ActionHeal, s.Faction)
	s.Stats.Intimacy += 3
	return InteractionResult{Accepted: true, Reaction: "grateful"}
}

func (s *SaveData) handleComfort() InteractionResult {
	s.Stats.Mood += 12
	s.Stats.Intimacy += 2
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionComfort, s.Faction)
	return InteractionResult{Accepted: true, Reaction: "warmed"}
}

// RegisterNeglect 由主循环在检测到长期无互动时调用,记账冷落代价。
func (s *SaveData) RegisterNeglect() {
	s.Stats.Intimacy -= 5
	clampAll(&s.Stats)
	s.Personality.DriftFromCare(ActionNeglect, s.Faction)
}
