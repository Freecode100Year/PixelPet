package pet

import "time"

// ============================================================================
// SaveData 是宠物的完整生命 —— 唯一真相源(single source of truth)。
//
// 设计铁律:
//   1. Personality(本性)出生定死,只能通过长期养育缓慢漂移,不可被用户一句话改写。
//   2. Faction(阵营)玩家可中途切换,但有转化期(Transition),非瞬间生效。
//   3. Identity(身份)玩家可自由设置,默认无性别。
//   4. 三者正交叠加,共同决定行为、台词、进化。
//
// 这个结构体就是每日备份到 GitHub 私有仓库的内容。换电脑拉下它,宠物原样复活。
// ============================================================================

type SaveData struct {
	Version     int          `json:"version"`      // 存档格式版本,用于未来迁移
	Identity    Identity     `json:"identity"`     // 身份层:可自由设置
	Personality Personality  `json:"personality"`  // 本性层:出生种子,只能养
	Faction     Faction      `json:"faction"`      // 养育层:可切换+转化期
	Stats       Stats        `json:"stats"`        // 实时状态:按时间衰减
	Quirks      []Quirk      `json:"quirks"`       // 怪癖:出生随机,独一无二
	Sprite      SpriteConfig `json:"sprite"`       // 外形:像素/ASCII/用户自定义图
	Graveyard   []Tombstone  `json:"graveyard"`    // 历代宠物墓碑
	LastSeen    time.Time    `json:"last_seen"`    // 上次退出时间,离线结算用
	Birthday    time.Time    `json:"birthday"`     // 出生时间,计算年龄
}

// ----------------------------------------------------------------------------
// 身份层 —— 玩家可自由设置,默认无性别(数字生命体不受生物性别约束)
// ----------------------------------------------------------------------------

type Identity struct {
	Name    string `json:"name"`    // 玩家命名,默认 "Digital Pet"
	Gender  string `json:"gender"`  // 见 Gender* 常量,默认 agender
	Pronoun string `json:"pronoun"` // 默认 "they/them",随 Gender 联动或手动指定
}

const (
	GenderAgender     = "agender" // 默认 —— 最简单、最易适配
	GenderMale        = "male"
	GenderFemale      = "female"
	GenderNonbinary   = "nonbinary"
	GenderGenderqueer = "genderqueer"
	GenderGenderfluid = "genderfluid" // 选这个 -> 称呼/皮肤可周期性自动变化
	GenderTransgender = "transgender"
)

// ----------------------------------------------------------------------------
// 本性层 —— 七轴性格光谱。出生定死,这是宠物"天生是谁"。
//
// 每轴 0.0 ~ 1.0。前五轴对应"全球最受欢迎伴侣特质"的正向端;
// 低分端不是 bug 而是 feature —— 有缺点的宠物才鲜活、才让人觉得"是我的"。
// 讨喜 != 有性格。多样性才是养成乐趣的来源。
// ----------------------------------------------------------------------------

type Personality struct {
	Kindness  float64 `json:"kindness"`  // 1=善良体贴   0=自私任性
	Stability float64 `json:"stability"` // 1=情绪稳定   0=喜怒无常
	Sincerity float64 `json:"sincerity"` // 1=真诚       0=爱耍心机(装病求关注)
	Loyalty   float64 `json:"loyalty"`   // 1=黏人忠诚   0=谁喂跟谁(日久才生情)
	Empathy   float64 `json:"empathy"`   // 1=有同理心   0=没眼色
	Energy    float64 `json:"energy"`    // 1=活泼外向   0=安静慵懒
	Gluttony  float64 `json:"gluttony"`  // 1=贪吃       0=挑食
}

// ----------------------------------------------------------------------------
// 养育层 —— 天使/恶魔阵营。玩家选择,可中途切换,但有转化期。
//
// 阵营 != 性格。一只天生 Kindness 低的宠物选天使阵营,会"别扭",
// 本性与教化的张力需要长期养育才能弥合 —— 这比纯随机有戏剧性。
// ----------------------------------------------------------------------------

type Faction struct {
	Alignment  string  `json:"alignment"`   // FactionAngel | FactionDemon
	Transition float64 `json:"transition"`  // 转化进度 0.0~1.0,切换后从 0 爬到 1
	SwitchCount int    `json:"switch_count"` // 横跳次数,够多解锁"混沌形态"彩蛋
}

const (
	FactionAngel = "angel" // 软萌天使:圆翅膀+光环,柔白/天蓝,治愈系
	FactionDemon = "demon" // 调皮小恶魔:小角+尖尾,暖橙/莓粉,贱萌(绝不恐怖系)
	FactionChaos = "chaos" // 隐藏:反复横跳解锁,半天使半恶魔
)

// ----------------------------------------------------------------------------
// 实时状态 —— 按真实时间衰减。离线结算补算这些。
// ----------------------------------------------------------------------------

type Stats struct {
	Hunger    float64 `json:"hunger"`    // 0=饿坏  100=饱
	Mood      float64 `json:"mood"`      // 0=低落  100=开心
	Cleanline float64 `json:"cleanline"` // 0=脏    100=干净(便便会拉低)
	Health    float64 `json:"health"`    // 0=病危  100=健康
	Energy    float64 `json:"energy"`    // 0=困    100=精力充沛
	Intimacy  float64 `json:"intimacy"`  // 亲密度:慢变量,按天变,冷落难买回
	AgeDays   int     `json:"age_days"`  // 年龄(天),决定生命周期阶段
	PoopCount int     `json:"poop_count"`// 当前地上的便便数量
	Alive     bool    `json:"alive"`     // 死亡不可逆
}

// ----------------------------------------------------------------------------
// 怪癖 —— 出生随机,每只独一无二。这是"自主+不完美"的载体。
// ----------------------------------------------------------------------------

type Quirk struct {
	ID   string `json:"id"`   // 如 "picky_eater", "scared_of_fast_cursor", "weird_sleeper"
	Name string `json:"name"` // 人类可读描述
}

// ----------------------------------------------------------------------------
// 外形 —— 像素默认 / ASCII 皮肤 / 用户自定义图(渲染层抽象成接口)
// ----------------------------------------------------------------------------

type SpriteConfig struct {
	Mode       string `json:"mode"`        // SpritePixel | SpriteASCII | SpriteCustom
	CustomPath string `json:"custom_path"` // 用户自定义图路径(Mode=custom 时)
	ApplyFactionGear bool `json:"apply_faction_gear"` // 是否在自定义图上叠加阵营配饰
}

const (
	SpritePixel  = "pixel"  // 默认:32x32 PNG,无插值放大,婴儿图式萌系
	SpriteASCII  = "ascii"  // 可选皮肤:块字符,终端极客风
	SpriteCustom = "custom" // 用户提供一张像素图,程序化动画(方案A)
)

// ----------------------------------------------------------------------------
// 墓碑 —— 死亡不可逆,历代宠物记录在案,翻看就是回忆
// ----------------------------------------------------------------------------

type Tombstone struct {
	Name      string    `json:"name"`
	AgeDays   int       `json:"age_days"`
	Faction   string    `json:"faction"`
	DiedAt    time.Time `json:"died_at"`
	Epitaph   string    `json:"epitaph"` // 根据生平自动生成的墓志铭
}

const CurrentSaveVersion = 1
