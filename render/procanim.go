package render

import "math"

// ============================================================================
// 程序化动画(方案 A 的核心)—— 让【一张静态像素图】变成会动的宠物。
//
// 用户只提供一张图,不要求动画帧。由这里施加变换"伪造"生命感:
//   idle  : 上下浮动 + 呼吸式缩放
//   walk  : 左右翻转 + squash & stretch(挤压拉伸,迪士尼动画十二原则之一)
//   drag  : 旋转 + 抖动
//   sleep : 缓慢深呼吸
//
// 这是纯数学,不依赖图形库,可单测。真实渲染器(像素/自定义)直接读这些参数
// 应用到 DrawImageOptions 的 GeoM 上。一张图也能很有生命力。
// ============================================================================

// Transform 是一帧的变换参数,渲染器据此变换 sprite。
type Transform struct {
	OffsetY float64 // 垂直位移(浮动)
	OffsetX float64 // 水平位移(走路/抖动)
	ScaleX  float64 // 水平缩放(squash & stretch + 朝向翻转用负值)
	ScaleY  float64 // 垂直缩放
	Rotation float64 // 旋转弧度(被拖起时)
}

// ComputeTransform 根据行为与相位计算该帧变换。phase 取 0~1 循环。
func ComputeTransform(st AnimState) Transform {
	t := Transform{ScaleX: 1, ScaleY: 1}
	// 用相位生成连续的正弦运动,避免离散感
	wave := math.Sin(st.Phase * 2 * math.Pi)

	switch st.Behavior {
	case "idle":
		// 轻微呼吸:上下浮 2px,纵向缩放 ±3%
		t.OffsetY = wave * 2
		t.ScaleY = 1 + wave*0.03
		t.ScaleX = 1 - wave*0.02 // 体积守恒,看起来像呼吸

	case "walk":
		// 走路:垂直小跳 + 挤压拉伸,落地帧压扁
		bounce := math.Abs(wave)
		t.OffsetY = -bounce * 3
		t.ScaleY = 1 + bounce*0.08
		t.ScaleX = 1 - bounce*0.05

	case "drag":
		// 被拎起来:左右摇摆旋转 + 高频抖动(挣扎)
		t.Rotation = wave * 0.25
		t.OffsetX = math.Sin(st.Phase*2*math.Pi*6) * 2 // 高频抖

	case "sleep":
		// 睡觉:缓慢深呼吸,幅度比 idle 大、频率低
		slow := math.Sin(st.Phase * math.Pi) // 半速
		t.ScaleY = 1 + slow*0.05
		t.OffsetY = slow * 1.5

	case "sick":
		// 生病:无力下垂 + 偶尔颤抖
		t.OffsetY = 1
		t.ScaleY = 0.96
		t.OffsetX = math.Sin(st.Phase*2*math.Pi*3) * 0.8
	}

	// 朝向:facing = -1 时水平翻转(负缩放)
	if st.Facing < 0 {
		t.ScaleX = -t.ScaleX
	}
	return t
}

// EaseOutBounce 落地弹跳缓动 —— 被拖起松手后自由落体弹地用。
func EaseOutBounce(x float64) float64 {
	const n1 = 7.5625
	const d1 = 2.75
	switch {
	case x < 1/d1:
		return n1 * x * x
	case x < 2/d1:
		x -= 1.5 / d1
		return n1*x*x + 0.75
	case x < 2.5/d1:
		x -= 2.25 / d1
		return n1*x*x + 0.9375
	default:
		x -= 2.625 / d1
		return n1*x*x + 0.984375
	}
}
