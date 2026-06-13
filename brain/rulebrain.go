package brain

import (
	"pixelpet/pet"
	"math/rand"
)

// ============================================================================
// RuleBrain —— 默认大脑。零依赖、零成本、断网可用。
//
// 每个(触发场景 × 语气标签)对应一组台词,按性格选语气,随机抽一句。
// 同样"饿了"这件事,不同性格说出完全不同的话 —— 这就是机制化的个性。
// ============================================================================

type RuleBrain struct {
	rng *rand.Rand
}

func NewRuleBrain(seed int64) *RuleBrain {
	return &RuleBrain{rng: rand.New(rand.NewSource(seed))}
}

func (b *RuleBrain) Name() string { return "RuleBrain" }

func (b *RuleBrain) Speak(ctx Context) string {
	tone := ToneTag(ctx.Save.Personality, ctx.Save.Faction)

	// 离线告状优先级最高
	if ctx.Trigger == TriggerGreeting && ctx.OfflineMsg != "" {
		return ctx.OfflineMsg
	}

	lines := pickLineSet(ctx.Trigger, tone, ctx.Hour)
	if len(lines) == 0 {
		lines = pickLineSet(ctx.Trigger, "sweet", ctx.Hour) // 兜底语气
	}
	if len(lines) == 0 {
		return "……"
	}
	return lines[b.rng.Intn(len(lines))]
}

// ----------------------------------------------------------------------------
// 台词库。生产环境应大幅扩充,这里给出有代表性的样本,覆盖主要语气与场景。
// 结构:lineDB[trigger][tone] = []string
// ----------------------------------------------------------------------------

var lineDB = map[string]map[string][]string{
	TriggerHungry: {
		"gentle":      {"主人…我有点饿了呢。", "可以给我做点好吃的吗?"},
		"moody":       {"饿了!现在就要吃!", "再不给我吃饭我要生气了哦。"},
		"aloof":       {"……肚子叫了。（别误会,不是想你）", "饭。"},
		"bubbly":      {"吃饭吃饭吃饭!今天吃什么呀!", "我饿啦~快投喂我!"},
		"mischievous": {"喂,本大爷饿了,还不快上贡!", "不给吃的我就把你鼠标藏起来哦~"},
		"sly":         {"我好像…快饿晕了…（偷瞄）", "唉,有人都不管我吃饭。"},
		"sweet":       {"我饿了,可以吃饭饭吗?", "肚子空空的~"},
		"softie_demon": {"哼,我才不饿…才怪,快喂我啦。", "勉为其难地…让你喂我一次。"},
		"cheeky":      {"投喂时间到!动作快点哦~", "饿了饿了,伺候本宝宝吃饭。"},
	},
	TriggerClicked: {
		"gentle":      {"你来啦,我好开心。", "摸摸我吧~"},
		"moody":       {"干嘛戳我啦!", "哼,你终于想起我了。"},
		"aloof":       {"……有事?", "别戳了。（其实有点开心）"},
		"bubbly":      {"嗨嗨!陪我玩嘛!", "你来找我啦!耶!"},
		"mischievous": {"嘿嘿,想我了吧?", "戳我也没用,除非你给我零食~"},
		"sweet":       {"你好呀主人~", "今天也要一起玩哦。"},
		"softie_demon": {"又来烦我了…（尾巴摇）", "看在你这么粘我的份上,理你一下。"},
		"cheeky":      {"找本宝宝有何贵干?", "嘿,陪我玩点坏事吧~"},
	},
	TriggerGreeting: {
		"gentle":      {"欢迎回来,我一直在等你。", "你回来啦,今天过得好吗?"},
		"aloof":       {"回来了啊。（其实等了很久）", "嗯,你回来了。"},
		"bubbly":      {"你回来啦!我超级想你的!", "终于回来啦!抱抱!"},
		"sweet":       {"欢迎回家~", "见到你真开心!"},
		"mischievous": {"哟,可算回来了,我都快无聊死了。", "回来啦?我趁你不在没干坏事哦,真的。"},
	},
	TriggerIdleTalk: {
		"gentle":      {"今天天气真好呢。", "和你在一起的每天都很温暖。"},
		"bubbly":      {"好无聊呀,陪我玩嘛~", "我刚刚发现了一个超好玩的东西!"},
		"aloof":       {"……（发呆中）", "无聊。"},
		"mischievous": {"嘿嘿,我在想要不要搞点小恶作剧。", "你说,把图标藏起来会怎么样呢~"},
		"sweet":       {"哼哼~（哼着小调）", "今天也是元气满满的一天!"},
	},
	TriggerStateShift: {
		"gentle":      {"我好像…不太舒服。", "感觉身体怪怪的。"},
		"sweet":       {"我是不是长大了一点?", "感觉有什么变化呢。"},
	},
	TriggerRefuse: {
		"moody":       {"不要!就是不要!", "哼,我才不听你的。"},
		"aloof":       {"……（无视）", "现在不想。"},
		"mischievous": {"偏不~你能拿我怎样?", "嘿嘿,我说不要就不要。"},
		"sweet":       {"现在不想要啦~", "晚点好不好嘛?"},
	},
}

// 时间感知:深夜场景的特殊台词,跨语气共用,优先级高于普通 idle。
var nightLines = map[string][]string{
	"gentle":      {"夜深了,你还在工作吗?早点休息呀。", "这么晚还不睡,要注意身体哦。"},
	"mischievous": {"都半夜了你还不睡?那我陪你熬夜搞事~", "夜猫子,我们是一伙的。"},
	"sweet":       {"打了个哈欠……困了,但想陪着你。", "夜里静悄悄的,就剩我们俩了呢。"},
}

func pickLineSet(trigger, tone string, hour int) []string {
	// 深夜 idle 特殊处理:感知真实时间,这是桌面宠物的独有温度
	if trigger == TriggerIdleTalk && (hour >= 23 || hour < 5) {
		if l, ok := nightLines[tone]; ok {
			return l
		}
		if l, ok := nightLines["sweet"]; ok {
			return l
		}
	}
	if byTone, ok := lineDB[trigger]; ok {
		if lines, ok := byTone[tone]; ok {
			return lines
		}
	}
	return nil
}

// 确保依赖被引用(pet 包用于类型签名一致性)
var _ = pet.FactionAngel
