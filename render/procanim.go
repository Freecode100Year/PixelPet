package render

import "math"

type Transform struct {
	OffsetY  float64
	OffsetX  float64
	ScaleX   float64
	ScaleY   float64
	Rotation float64
}

func ComputeTransform(st AnimState) Transform {
	t := Transform{ScaleX: 1, ScaleY: 1}
	wave := math.Sin(st.Phase * 2 * math.Pi)

	switch st.Behavior {
	case "idle":
		t.OffsetY = wave * 2
		t.ScaleY = 1 + wave*0.03
		t.ScaleX = 1 - wave*0.02

	case "walk":
		bounce := math.Abs(wave)
		t.OffsetY = -bounce * 3
		t.ScaleY = 1 + bounce*0.08
		t.ScaleX = 1 - bounce*0.05

	case "drag":
		t.Rotation = wave * 0.25
		t.OffsetX = math.Sin(st.Phase*2*math.Pi*6) * 2

	case "sleep":
		slow := math.Sin(st.Phase * math.Pi)
		t.ScaleY = 1 + slow*0.05
		t.OffsetY = slow * 1.5

	case "sick":
		t.OffsetY = 1
		t.ScaleY = 0.96
		t.OffsetX = math.Sin(st.Phase*2*math.Pi*3) * 0.8

	case "dead":
		t.OffsetY = 0
	}

	if st.Facing < 0 {
		t.ScaleX = -t.ScaleX
	}
	return t
}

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
