package render

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type SpriteSheet struct {
	frames map[string]map[string][]*ebiten.Image // [lifeStage][behavior][]frames
	gear   map[string]*ebiten.Image
	icons  map[string]*ebiten.Image
}

func (ss *SpriteSheet) GetFrame(stage, behavior string, frame int) *ebiten.Image {
	byBehavior, ok := ss.frames[stage]
	if !ok {
		byBehavior = ss.frames["adult"]
	}
	frames, ok := byBehavior[behavior]
	if !ok {
		frames = byBehavior["idle"]
	}
	if len(frames) == 0 {
		return ebiten.NewImage(32, 32)
	}
	return frames[frame%len(frames)]
}

var (
	colBody      = color.RGBA{0xFF, 0xF0, 0xE0, 0xFF}
	colOutline   = color.RGBA{0x6B, 0x4B, 0x3A, 0xFF}
	colEye       = color.RGBA{0x2C, 0x1A, 0x10, 0xFF}
	colHighlight = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	colCheek     = color.RGBA{0xFF, 0xB0, 0xB0, 0x80}
	colMouth     = color.RGBA{0xE0, 0x70, 0x70, 0xFF}
	colMouthOpen = color.RGBA{0xC0, 0x50, 0x50, 0xFF}
	colWing      = color.RGBA{0xCC, 0xE5, 0xFF, 0xC0}
	colHalo      = color.RGBA{0xFF, 0xE0, 0x80, 0xFF}
	colHorn      = color.RGBA{0xFF, 0xA0, 0x60, 0xFF}
	colTail      = color.RGBA{0xFF, 0x90, 0x70, 0xFF}
	colPoop      = color.RGBA{0x8B, 0x6B, 0x4B, 0xFF}
	colHeart     = color.RGBA{0xFF, 0x60, 0x80, 0xFF}
	colZzz       = color.RGBA{0x80, 0xA0, 0xFF, 0xC0}
	colSweat     = color.RGBA{0x60, 0xC0, 0xFF, 0xC0}
	colEggShell  = color.RGBA{0xFF, 0xF8, 0xF0, 0xFF}
	colEggSpot   = color.RGBA{0xFF, 0xD0, 0xB0, 0xFF}
	colEggCrack  = color.RGBA{0xCC, 0xB0, 0x90, 0xFF}
)

func GenerateSprites() *SpriteSheet {
	ss := &SpriteSheet{
		frames: make(map[string]map[string][]*ebiten.Image),
		gear:   make(map[string]*ebiten.Image),
		icons:  make(map[string]*ebiten.Image),
	}
	behaviors := []string{"idle", "walk", "sleep", "sick", "eat", "drag", "chase", "fall", "dead"}
	for _, stage := range []string{"egg", "baby", "child", "adult"} {
		ss.frames[stage] = make(map[string][]*ebiten.Image)
		for _, b := range behaviors {
			ss.frames[stage][b] = genFrames(stage, b)
		}
	}
	ss.gear["angel"] = genAngelGear()
	ss.gear["demon"] = genDemonGear()
	ss.gear["chaos"] = genChaosGear()
	ss.icons["poop"] = genPoopIcon()
	ss.icons["heart"] = genHeartIcon()
	ss.icons["zzz"] = genZzzIcon()
	ss.icons["sweat"] = genSweatIcon()
	return ss
}

func genFrames(stage, behavior string) []*ebiten.Image {
	switch stage {
	case "egg":
		return genEgg(behavior)
	case "baby":
		return genBaby(behavior)
	case "child":
		return genChild(behavior)
	default:
		return genAdult(behavior)
	}
}

// ---------------------------------------------------------------------------
// 绘制辅助:共用的身体部位绘制
// ---------------------------------------------------------------------------

func drawHead(img *ebiten.Image, cx, cy, r float32) {
	vector.DrawFilledCircle(img, cx, cy, r, colBody, false)
	vector.StrokeCircle(img, cx, cy, r, 1, colOutline, false)
}

func drawBody(img *ebiten.Image, cx, cy, r float32) {
	vector.DrawFilledCircle(img, cx, cy, r, colBody, false)
	vector.StrokeCircle(img, cx, cy, r, 1, colOutline, false)
}

func drawFoot(img *ebiten.Image, cx, cy, r float32) {
	vector.DrawFilledCircle(img, cx, cy, r, colBody, false)
	vector.StrokeCircle(img, cx, cy, r, 1, colOutline, false)
}

func drawOpenEyes(img *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(img, cx-4, cy, 2.5, colEye, false)
	vector.DrawFilledCircle(img, cx+4, cy, 2.5, colEye, false)
	vector.DrawFilledCircle(img, cx-3, cy-1, 0.8, colHighlight, false)
	vector.DrawFilledCircle(img, cx+5, cy-1, 0.8, colHighlight, false)
}

func drawBlinkEyes(img *ebiten.Image, cx, cy float32) {
	vector.StrokeLine(img, cx-6, cy, cx-2, cy, 1.5, colEye, false)
	vector.StrokeLine(img, cx+2, cy, cx+6, cy, 1.5, colEye, false)
}

func drawSleepEyes(img *ebiten.Image, cx, cy float32) {
	drawArc(img, cx-4, cy, 2, colEye)
	drawArc(img, cx+4, cy, 2, colEye)
}

func drawSickEyes(img *ebiten.Image, cx, cy float32) {
	s := float32(1.5)
	vector.StrokeLine(img, cx-5, cy-s, cx-3, cy+s, 1.2, colEye, false)
	vector.StrokeLine(img, cx-3, cy-s, cx-5, cy+s, 1.2, colEye, false)
	vector.StrokeLine(img, cx+3, cy-s, cx+5, cy+s, 1.2, colEye, false)
	vector.StrokeLine(img, cx+5, cy-s, cx+3, cy+s, 1.2, colEye, false)
}

func drawHappyEyes(img *ebiten.Image, cx, cy float32) {
	drawArc(img, cx-4, cy, 2, colEye)
	drawArc(img, cx+4, cy, 2, colEye)
}

func drawSurprisedEyes(img *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(img, cx-4, cy, 3, colEye, false)
	vector.DrawFilledCircle(img, cx+4, cy, 3, colEye, false)
	vector.DrawFilledCircle(img, cx-3.5, cy-1.2, 1.2, colHighlight, false)
	vector.DrawFilledCircle(img, cx+4.5, cy-1.2, 1.2, colHighlight, false)
}

func drawArc(img *ebiten.Image, cx, cy, r float32, clr color.Color) {
	vector.StrokeLine(img, cx-r, cy, cx-r*0.5, cy-r*0.5, 1, clr, false)
	vector.StrokeLine(img, cx-r*0.5, cy-r*0.5, cx, cy-r*0.6, 1, clr, false)
	vector.StrokeLine(img, cx, cy-r*0.6, cx+r*0.5, cy-r*0.5, 1, clr, false)
	vector.StrokeLine(img, cx+r*0.5, cy-r*0.5, cx+r, cy, 1, clr, false)
}

func drawCheeks(img *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(img, cx-7, cy+2, 2, colCheek, false)
	vector.DrawFilledCircle(img, cx+7, cy+2, 2, colCheek, false)
}

func drawSmile(img *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(img, cx, cy, 1, colMouth, false)
}

func drawOpenMouth(img *ebiten.Image, cx, cy float32) {
	vector.DrawFilledCircle(img, cx, cy, 1.8, colMouthOpen, false)
	vector.DrawFilledCircle(img, cx, cy-0.5, 0.8, colMouth, false)
}

func drawSadMouth(img *ebiten.Image, cx, cy float32) {
	drawArc(img, cx, cy+1.5, 1.5, colMouth)
}

// ---------------------------------------------------------------------------
// 成体 (adult) 各行为帧
// ---------------------------------------------------------------------------

func genAdult(behavior string) []*ebiten.Image {
	switch behavior {
	case "idle":
		return []*ebiten.Image{adultFrame("open", "smile", 0), adultFrame("blink", "smile", 0)}
	case "walk":
		return []*ebiten.Image{adultFrame("open", "smile", -1), adultFrame("open", "smile", 1)}
	case "sleep":
		return []*ebiten.Image{adultFrame("sleep", "smile", 0)}
	case "sick":
		return []*ebiten.Image{adultFrame("sick", "sad", 0)}
	case "eat":
		return []*ebiten.Image{adultFrame("happy", "open", 0)}
	case "drag":
		return []*ebiten.Image{adultFrame("surprised", "open", 0)}
	case "chase":
		return []*ebiten.Image{adultFrame("open", "smile", -1), adultFrame("open", "smile", 1)}
	case "fall":
		return []*ebiten.Image{adultFrame("surprised", "open", 0)}
	case "dead":
		return []*ebiten.Image{tombstoneFrame()}
	default:
		return []*ebiten.Image{adultFrame("open", "smile", 0)}
	}
}

func adultFrame(eyes, mouth string, footShift int) *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	hx, hy := float32(16), float32(12)
	bx, by := float32(16), float32(23)

	drawHead(img, hx, hy, 9)
	drawBody(img, bx, by, 6)

	lf, rf := float32(12), float32(20)
	fy := float32(28)
	switch footShift {
	case -1:
		lf, rf = 11, 19
	case 1:
		lf, rf = 13, 21
	}
	drawFoot(img, lf, fy, 2)
	drawFoot(img, rf, fy, 2)

	switch eyes {
	case "open":
		drawOpenEyes(img, hx, hy-1)
	case "blink":
		drawBlinkEyes(img, hx, hy-1)
	case "sleep":
		drawSleepEyes(img, hx, hy-1)
	case "sick":
		drawSickEyes(img, hx, hy-1)
	case "happy":
		drawHappyEyes(img, hx, hy-1)
	case "surprised":
		drawSurprisedEyes(img, hx, hy-1)
	}

	drawCheeks(img, hx, hy)

	switch mouth {
	case "smile":
		drawSmile(img, hx, hy+4)
	case "open":
		drawOpenMouth(img, hx, hy+4)
	case "sad":
		drawSadMouth(img, hx, hy+4)
	}
	return img
}

// ---------------------------------------------------------------------------
// 成长期 (child) — 略小,更圆
// ---------------------------------------------------------------------------

func genChild(behavior string) []*ebiten.Image {
	switch behavior {
	case "idle":
		return []*ebiten.Image{childFrame("open"), childFrame("blink")}
	case "walk":
		return []*ebiten.Image{childFrame("open"), childFrame("open")}
	case "sleep":
		return []*ebiten.Image{childFrame("sleep")}
	case "sick":
		return []*ebiten.Image{childFrame("sick")}
	case "dead":
		return []*ebiten.Image{tombstoneFrame()}
	default:
		return []*ebiten.Image{childFrame("open")}
	}
}

func childFrame(eyes string) *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	drawHead(img, 16, 14, 8)
	drawBody(img, 16, 24, 5)
	drawFoot(img, 13, 28, 1.8)
	drawFoot(img, 19, 28, 1.8)

	switch eyes {
	case "open":
		drawOpenEyes(img, 16, 13)
	case "blink":
		drawBlinkEyes(img, 16, 13)
	case "sleep":
		drawSleepEyes(img, 16, 13)
	case "sick":
		drawSickEyes(img, 16, 13)
	}
	drawCheeks(img, 16, 13)
	drawSmile(img, 16, 18)
	return img
}

// ---------------------------------------------------------------------------
// 幼体 (baby) — 几乎全是头,超大眼
// ---------------------------------------------------------------------------

func genBaby(behavior string) []*ebiten.Image {
	switch behavior {
	case "idle":
		return []*ebiten.Image{babyFrame(false), babyFrame(true)}
	case "sleep":
		return []*ebiten.Image{babySleep()}
	case "dead":
		return []*ebiten.Image{tombstoneFrame()}
	default:
		return []*ebiten.Image{babyFrame(false)}
	}
}

func babyFrame(blink bool) *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	drawHead(img, 16, 16, 10)
	drawBody(img, 16, 27, 3)
	if blink {
		drawBlinkEyes(img, 16, 14)
	} else {
		vector.DrawFilledCircle(img, 12, 14, 3, colEye, false)
		vector.DrawFilledCircle(img, 20, 14, 3, colEye, false)
		vector.DrawFilledCircle(img, 13, 13, 1.2, colHighlight, false)
		vector.DrawFilledCircle(img, 21, 13, 1.2, colHighlight, false)
	}
	drawCheeks(img, 16, 15)
	drawSmile(img, 16, 20)
	return img
}

func babySleep() *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	drawHead(img, 16, 16, 10)
	drawBody(img, 16, 27, 3)
	drawSleepEyes(img, 16, 14)
	drawCheeks(img, 16, 15)
	drawSmile(img, 16, 20)
	return img
}

// ---------------------------------------------------------------------------
// 蛋 (egg)
// ---------------------------------------------------------------------------

func genEgg(behavior string) []*ebiten.Image {
	if behavior == "dead" {
		return []*ebiten.Image{tombstoneFrame()}
	}
	return []*ebiten.Image{eggFrame(0), eggFrame(1)}
}

func eggFrame(variant int) *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	vector.DrawFilledCircle(img, 16, 18, 9, colEggShell, false)
	vector.DrawFilledCircle(img, 16, 15, 8, colEggShell, false)
	vector.StrokeCircle(img, 16, 18, 9, 1, colOutline, false)
	vector.StrokeCircle(img, 16, 15, 8, 0.5, colEggShell, false)
	vector.DrawFilledCircle(img, 12, 16, 2, colEggSpot, false)
	vector.DrawFilledCircle(img, 20, 20, 1.5, colEggSpot, false)
	if variant == 1 {
		vector.StrokeLine(img, 13, 12, 16, 14, 0.8, colEggCrack, false)
		vector.StrokeLine(img, 16, 14, 18, 12, 0.8, colEggCrack, false)
	}
	return img
}

// ---------------------------------------------------------------------------
// 墓碑 (tombstone) — 柔和的圆角小墓碑 + 光圈
// ---------------------------------------------------------------------------

func tombstoneFrame() *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	stoneCol := color.RGBA{0xC0, 0xC0, 0xD0, 0xFF}
	stoneOutline := color.RGBA{0x80, 0x80, 0x90, 0xFF}
	grassCol := color.RGBA{0x70, 0xC0, 0x70, 0xFF}

	vector.DrawFilledCircle(img, 16, 12, 8, stoneCol, false)
	vector.DrawFilledRect(img, 8, 12, 16, 14, stoneCol, false)
	vector.StrokeCircle(img, 16, 12, 8, 1, stoneOutline, false)
	vector.StrokeRect(img, 8, 12, 16, 14, 1, stoneOutline, false)
	vector.DrawFilledRect(img, 9, 12, 14, 2, stoneCol, false)

	vector.StrokeLine(img, 16, 14, 16, 22, 1.5, stoneOutline, false)
	vector.StrokeLine(img, 13, 17, 19, 17, 1.5, stoneOutline, false)

	vector.StrokeCircle(img, 16, 4, 4, 1.2, colHalo, false)

	vector.DrawFilledRect(img, 4, 26, 24, 4, grassCol, false)
	vector.DrawFilledCircle(img, 8, 26, 2, grassCol, false)
	vector.DrawFilledCircle(img, 16, 26, 2.5, grassCol, false)
	vector.DrawFilledCircle(img, 24, 26, 2, grassCol, false)

	flowerCol := color.RGBA{0xFF, 0xB0, 0xD0, 0xFF}
	vector.DrawFilledCircle(img, 22, 24, 1.5, flowerCol, false)
	vector.DrawFilledCircle(img, 10, 25, 1.2, flowerCol, false)

	return img
}

// ---------------------------------------------------------------------------
// 阵营配饰
// ---------------------------------------------------------------------------

func genAngelGear() *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	vector.StrokeCircle(img, 16, 2, 4, 1.5, colHalo, false)
	drawWing(img, 3, 16, false)
	drawWing(img, 29, 16, true)
	return img
}

func drawWing(img *ebiten.Image, cx, cy float32, flip bool) {
	d := float32(1)
	if flip {
		d = -1
	}
	vector.DrawFilledCircle(img, cx+d*2, cy-2, 3, colWing, false)
	vector.DrawFilledCircle(img, cx+d*3, cy, 2.5, colWing, false)
	vector.DrawFilledCircle(img, cx+d*2, cy+2, 2, colWing, false)
}

func genDemonGear() *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	// 小角
	vector.StrokeLine(img, 10, 5, 8, 0, 2, colHorn, false)
	vector.StrokeLine(img, 22, 5, 24, 0, 2, colHorn, false)
	// 尖尾
	vector.StrokeLine(img, 26, 22, 30, 18, 1.5, colTail, false)
	vector.StrokeLine(img, 30, 18, 31, 15, 1.5, colTail, false)
	vector.DrawFilledCircle(img, 31, 14, 1.5, colHeart, false)
	return img
}

func genChaosGear() *ebiten.Image {
	img := ebiten.NewImage(32, 32)
	drawWing(img, 3, 16, false)
	vector.StrokeLine(img, 22, 5, 24, 0, 2, colHorn, false)
	return img
}

// ---------------------------------------------------------------------------
// 状态图标
// ---------------------------------------------------------------------------

func genPoopIcon() *ebiten.Image {
	img := ebiten.NewImage(8, 8)
	vector.DrawFilledCircle(img, 4, 5, 2.5, colPoop, false)
	vector.DrawFilledCircle(img, 4, 3.5, 1.8, colPoop, false)
	vector.DrawFilledCircle(img, 4, 2.5, 1, colPoop, false)
	return img
}

func genHeartIcon() *ebiten.Image {
	img := ebiten.NewImage(8, 8)
	vector.DrawFilledCircle(img, 3, 3, 1.8, colHeart, false)
	vector.DrawFilledCircle(img, 5, 3, 1.8, colHeart, false)
	vector.DrawFilledRect(img, 1.5, 3.5, 5, 3, colHeart, false)
	return img
}

func genZzzIcon() *ebiten.Image {
	img := ebiten.NewImage(8, 8)
	vector.StrokeLine(img, 2, 2, 6, 2, 1.2, colZzz, false)
	vector.StrokeLine(img, 6, 2, 2, 5, 1.2, colZzz, false)
	vector.StrokeLine(img, 2, 5, 6, 5, 1.2, colZzz, false)
	return img
}

func genSweatIcon() *ebiten.Image {
	img := ebiten.NewImage(8, 8)
	vector.DrawFilledCircle(img, 4, 5, 1.5, colSweat, false)
	vector.StrokeLine(img, 4, 1, 4, 4, 1.5, colSweat, false)
	return img
}
