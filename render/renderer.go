package render

import "pixelpet/pet"

// ============================================================================
// 渲染层抽象 —— 像素默认 / ASCII 皮肤 / 用户自定义图,共用同一接口。
//
// 这是"渲染层也插件化"的体现:核心逻辑不关心宠物长什么样,
// 只通过 Renderer 接口请求"画出处于某状态的宠物"。
//
// 三种实现:
//   PixelRenderer  —— 默认。32x32 sprite,无插值放大,婴儿图式萌系。
//   ASCIIRenderer  —— 可选皮肤。块字符,终端极客风。资源是文本文件,记事本可改。
//   CustomRenderer —— 用户提供一张静态像素图,施加【程序化动画】(方案A):
//                     呼吸浮动、走路 squash&stretch、被拖旋转抖动。零门槛。
// ============================================================================

// AnimState 描述"此刻该画成什么样",由行为状态机产出,喂给 Renderer。
type AnimState struct {
	Behavior  string  // idle / walk / drag / sleep / sick / eat ...
	Facing    int     // -1 左, +1 右
	Frame     int     // 当前帧序号(程序化动画用相位)
	Phase     float64 // 0~1 动画相位,驱动浮动/缩放
	LifeStage string  // egg/baby/child/adult
	Faction   string  // 决定叠加的配饰(翅膀光环 / 角尾巴)
	Transition float64 // 阵营转化进度,渐变配饰
	// 状态叠加图标(由程序另画,不依赖宠物换帧)
	ShowPoop  int  // 便便数量
	ShowSweat bool // 生病冒汗
	ShowZzz   bool // 睡觉
	ShowHeart bool // 开心/被安慰
	Bubble    string // 头顶台词气泡(空则不显示)
}

// Renderer 把 AnimState 画到目标上。具体目标(窗口/canvas)由实现决定。
type Renderer interface {
	// Draw 渲染一帧。target 是实现相关的画布句柄。
	Draw(target any, st AnimState)
	// Mode 返回渲染模式名(pixel/ascii/custom)。
	Mode() string
}

// NewRenderer 工厂:按存档的 SpriteConfig 选择实现。
func NewRenderer(cfg pet.SpriteConfig) Renderer {
	switch cfg.Mode {
	case pet.SpriteASCII:
		return NewASCIIRenderer()
	case pet.SpriteCustom:
		return NewCustomRenderer(cfg.CustomPath, cfg.ApplyFactionGear)
	default:
		return NewPixelRenderer()
	}
}

// ----------------------------------------------------------------------------
// 行为 -> 动画的映射:把宠物状态翻译成 AnimState。
// 这是状态机与渲染层的桥梁,纯逻辑、可单测、无图形依赖。
// ----------------------------------------------------------------------------

// BuildAnimState 综合存档状态 + 行为 + 相位,产出一帧的渲染指令。
func BuildAnimState(s *pet.SaveData, behavior string, facing int, phase float64, bubble string) AnimState {
	return AnimState{
		Behavior:   behavior,
		Facing:     facing,
		Frame:      int(phase * 4), // 简化:4 帧循环
		Phase:      phase,
		LifeStage:  s.Stats.LifeStage(),
		Faction:    s.Faction.Alignment,
		Transition: s.Faction.Transition,
		ShowPoop:   s.Stats.PoopCount,
		ShowSweat:  s.Stats.Health < 40,
		ShowZzz:    behavior == "sleep",
		ShowHeart:  behavior == "eat" || behavior == "comfort",
		Bubble:     bubble,
	}
}
