package render

import (
	"bytes"
	"pixelpet/brain"
	"pixelpet/pet"
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	winW         = 160
	winH         = 180
	groundMargin = 60
	walkSpeed    = 0.8
	tickEvery    = time.Second
	autoSaveEvery = 5 * time.Minute
	bubbleDuration = 4.0
)

func WindowSize() (int, int) { return winW, winH }

type menuItem struct {
	label  string
	action string
}

var menuItems = []menuItem{
	{"Feed", pet.ActionFeed},
	{"Snack", pet.ActionSnack},
	{"Play", pet.ActionPlay},
	{"Clean", pet.ActionClean},
	{"Sleep", pet.ActionSleep},
	{"Heal", pet.ActionHeal},
	{"Pat", pet.ActionComfort},
}

type Game struct {
	save     *pet.SaveData
	mind     brain.Brain
	renderer Renderer
	behavior *pet.Behavior
	limiter  *pet.ProactiveLimiter
	onSave   func(*pet.SaveData)

	winX, winY     float64
	screenW, screenH int
	phase          float64
	lastTick       time.Time
	lastAutoSave   time.Time
	rng            *rand.Rand

	dragging       bool
	dragStartX     int
	dragStartY     int
	dragMoved      bool

	falling        bool
	fallFrom       float64
	fallTarget     float64
	fallProgress   float64

	menuOpen       bool
	bubble         string
	bubbleTimer    float64

	fontFace       *text.GoTextFace
	fontSmall      *text.GoTextFace
	fontLoaded     bool
}

func RunWindow(save *pet.SaveData, mind brain.Brain, renderer Renderer, onSave func(*pet.SaveData)) error {
	now := time.Now()
	seed := now.UnixNano()

	g := &Game{
		save:     save,
		mind:     mind,
		renderer: renderer,
		behavior: pet.NewBehavior(seed),
		limiter:  pet.NewProactiveLimiter(3),
		onSave:   onSave,
		rng:      rand.New(rand.NewSource(seed)),
		lastTick: now,
		lastAutoSave: now,
	}

	g.loadFont()

	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowSize(winW, winH)
	ebiten.SetWindowTitle("DeskPet")
	ebiten.SetWindowMousePassthrough(false)

	m := ebiten.Monitor()
	g.screenW, g.screenH = m.Size()
	g.winX = float64(g.screenW)/2 - float64(winW)/2
	g.fallTarget = float64(g.screenH) - float64(winH) - groundMargin
	g.winY = g.fallTarget

	ebiten.SetWindowPosition(int(g.winX), int(g.winY))

	op := &ebiten.RunGameOptions{}
	op.ScreenTransparent = true
	return ebiten.RunGameWithOptions(g, op)
}

// ---------------------------------------------------------------------------
// Ebitengine 三件套
// ---------------------------------------------------------------------------

func (g *Game) Update() error {
	now := time.Now()

	if g.handleInput() {
		return nil
	}

	if g.falling {
		g.fallProgress += 1.0 / 30
		if g.fallProgress >= 1.0 {
			g.fallProgress = 1.0
			g.falling = false
		}
		t := EaseOutBounce(g.fallProgress)
		g.winY = g.fallFrom + (g.fallTarget-g.fallFrom)*t
		ebiten.SetWindowPosition(int(g.winX), int(g.winY))
		return nil
	}

	if dt := now.Sub(g.lastTick); dt >= tickEvery {
		g.save.Stats.Tick(dt, g.save.Personality, g.save.Faction)
		g.save.Faction.ApplyTransition(dt)
		g.lastTick = now

		hour := now.Hour()
		userIdle := false
		switched := g.behavior.Update(&g.save.Stats, g.dragging, userIdle, hour, g.save.Personality)

		if g.save.Stats.Hunger < 25 && g.bubble == "" {
			g.setBubble(g.mind.Speak(brain.Context{
				Save: g.save, Trigger: brain.TriggerHungry, Hour: hour,
			}))
		} else if switched && g.limiter.Allow() && g.rng.Float64() < 0.4 {
			g.setBubble(g.mind.Speak(brain.Context{
				Save: g.save, Trigger: brain.TriggerIdleTalk, Hour: hour,
			}))
		}
	}

	g.phase += 1.0 / 60
	if g.phase > 1 {
		g.phase -= 1
	}

	if g.bubbleTimer > 0 {
		g.bubbleTimer -= 1.0 / 60
		if g.bubbleTimer <= 0 {
			g.bubble = ""
			g.bubbleTimer = 0
		}
	}

	if g.behavior.Current == pet.BehaviorWalk || g.behavior.Current == pet.BehaviorChase {
		speed := walkSpeed
		if g.behavior.Current == pet.BehaviorChase {
			speed = walkSpeed * 2
		}
		g.winX += speed * float64(g.behavior.Facing)
		if g.winX < 0 {
			g.winX = 0
			g.behavior.Facing = 1
		} else if g.winX > float64(g.screenW-winW) {
			g.winX = float64(g.screenW - winW)
			g.behavior.Facing = -1
		}
		ebiten.SetWindowPosition(int(g.winX), int(g.winY))
	}

	if now.Sub(g.lastAutoSave) >= autoSaveEvery {
		g.save.LastSeen = now
		if g.onSave != nil {
			g.onSave(g.save)
		}
		g.lastAutoSave = now
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// 透明背景 — 不 Fill,让 ScreenTransparent 生效
	anim := BuildAnimState(g.save, g.behavior.Current, g.behavior.Facing, g.phase, g.bubble)
	g.renderer.Draw(screen, anim)
	g.drawStatusIcons(screen, anim)
	g.drawBubble(screen)
	if g.menuOpen {
		g.drawMenu(screen)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return winW, winH
}

// ---------------------------------------------------------------------------
// 输入处理
// ---------------------------------------------------------------------------

func (g *Game) handleInput() bool {
	mx, my := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if g.menuOpen {
			action := g.hitMenu(mx, my)
			if action != "" {
				g.executeAction(action)
				g.menuOpen = false
				return true
			}
			g.menuOpen = false
			return true
		}
		g.dragging = true
		g.dragStartX, g.dragStartY = mx, my
		g.dragMoved = false
		return false
	}

	if g.dragging {
		wpx, wpy := ebiten.WindowPosition()
		screenX := wpx + mx
		screenY := wpy + my
		newX := float64(screenX - g.dragStartX)
		newY := float64(screenY - g.dragStartY)
		if math.Abs(newX-g.winX) > 3 || math.Abs(newY-g.winY) > 3 {
			g.dragMoved = true
		}
		if g.dragMoved {
			g.winX = newX
			g.winY = newY
			ebiten.SetWindowPosition(int(g.winX), int(g.winY))
		}
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		wasDragging := g.dragging
		g.dragging = false
		if wasDragging && g.dragMoved {
			if g.winY < g.fallTarget-10 {
				g.falling = true
				g.fallFrom = g.winY
				g.fallProgress = 0
			} else {
				g.winY = g.fallTarget
				ebiten.SetWindowPosition(int(g.winX), int(g.winY))
			}
			return true
		}
		if wasDragging && !g.dragMoved {
			g.menuOpen = !g.menuOpen
			return true
		}
	}
	return false
}

func (g *Game) executeAction(action string) {
	result := g.save.Interact(action, "")
	var trigger string
	if result.Accepted {
		trigger = brain.TriggerClicked
	} else {
		trigger = brain.TriggerRefuse
	}
	msg := g.mind.Speak(brain.Context{
		Save: g.save, Trigger: trigger, Reaction: result.Reaction, Hour: time.Now().Hour(),
	})
	if result.Message != "" {
		msg = result.Message
	}
	g.setBubble(msg)
}

func (g *Game) setBubble(msg string) {
	if msg == "" || msg == "……" {
		return
	}
	g.bubble = msg
	g.bubbleTimer = bubbleDuration
}

// ---------------------------------------------------------------------------
// 菜单绘制与碰撞
// ---------------------------------------------------------------------------

const (
	menuX     = 4
	menuY     = 4
	menuItemW = 50
	menuItemH = 18
	menuGap   = 2
)

var menuColors = []color.RGBA{
	{0xFF, 0xA0, 0x70, 0xE0},
	{0xFF, 0xC0, 0x80, 0xE0},
	{0x80, 0xD0, 0xFF, 0xE0},
	{0xA0, 0xA0, 0xFF, 0xE0},
	{0xFF, 0x80, 0x80, 0xE0},
	{0x80, 0xFF, 0xA0, 0xE0},
	{0xFF, 0xB0, 0xD0, 0xE0},
}

func (g *Game) drawMenu(screen *ebiten.Image) {
	cols := 2
	for i, item := range menuItems {
		col := i % cols
		row := i / cols
		x := float32(menuX + col*(menuItemW+menuGap))
		y := float32(menuY + row*(menuItemH+menuGap))
		ci := i % len(menuColors)
		vector.DrawFilledRect(screen, x, y, float32(menuItemW), float32(menuItemH), menuColors[ci], false)
		vector.StrokeRect(screen, x, y, float32(menuItemW), float32(menuItemH), 1, colOutline, false)

		if g.fontSmall != nil {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(x)+4, float64(y)+2)
			op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
			text.Draw(screen, item.label, g.fontSmall, op)
		}
	}
}

func (g *Game) hitMenu(mx, my int) string {
	cols := 2
	for i, item := range menuItems {
		col := i % cols
		row := i / cols
		x := menuX + col*(menuItemW+menuGap)
		y := menuY + row*(menuItemH+menuGap)
		if mx >= x && mx < x+menuItemW && my >= y && my < y+menuItemH {
			return item.action
		}
	}
	return ""
}

// ---------------------------------------------------------------------------
// 气泡
// ---------------------------------------------------------------------------

func (g *Game) drawBubble(screen *ebiten.Image) {
	if g.bubble == "" {
		return
	}
	bx, by := float32(8), float32(winH-42)
	bw, bh := float32(winW-16), float32(36)
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{0xFF, 0xFF, 0xFF, 0xDD}, false)
	vector.StrokeRect(screen, bx, by, bw, bh, 1, colOutline, false)

	if g.fontFace != nil {
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(bx)+4, float64(by)+4)
		op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
		msg := g.bubble
		if len([]rune(msg)) > 16 {
			msg = string([]rune(msg)[:16]) + "…"
		}
		text.Draw(screen, msg, g.fontFace, op)
	}
}

// ---------------------------------------------------------------------------
// 状态图标
// ---------------------------------------------------------------------------

func (g *Game) drawStatusIcons(screen *ebiten.Image, st AnimState) {
	pr, ok := g.renderer.(*PixelRenderer)
	if !ok {
		return
	}
	ix := float64(winW) - 12
	iy := float64(20)
	iconScale := 1.5

	if st.ShowZzz {
		if ico := pr.GetIcon("zzz"); ico != nil {
			g.drawIcon(screen, ico, ix, iy, iconScale)
			iy += 12
		}
	}
	if st.ShowSweat {
		if ico := pr.GetIcon("sweat"); ico != nil {
			g.drawIcon(screen, ico, ix, iy, iconScale)
			iy += 12
		}
	}
	if st.ShowHeart {
		if ico := pr.GetIcon("heart"); ico != nil {
			g.drawIcon(screen, ico, ix, iy, iconScale)
			iy += 12
		}
	}
	if st.ShowPoop > 0 {
		if ico := pr.GetIcon("poop"); ico != nil {
			for i := 0; i < st.ShowPoop && i < 3; i++ {
				g.drawIcon(screen, ico, 4+float64(i)*10, float64(winH)-16, iconScale)
			}
		}
	}
}

func (g *Game) drawIcon(screen, ico *ebiten.Image, x, y, scale float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(ico, op)
}

// ---------------------------------------------------------------------------
// 字体加载(CJK 系统字体)
// ---------------------------------------------------------------------------

func (g *Game) loadFont() {
	var paths []string
	switch runtime.GOOS {
	case "windows":
		paths = []string{
			`C:\Windows\Fonts\msyh.ttc`,
			`C:\Windows\Fonts\simhei.ttf`,
			`C:\Windows\Fonts\simsun.ttc`,
			`C:\Windows\Fonts\segoeui.ttf`,
		}
	case "darwin":
		paths = []string{
			"/System/Library/Fonts/PingFang.ttc",
			"/System/Library/Fonts/STHeiti Light.ttc",
			"/System/Library/Fonts/Helvetica.ttc",
		}
	default:
		paths = []string{
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
		}
	}

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			continue
		}
		g.fontFace = &text.GoTextFace{Source: source, Size: 11}
		g.fontSmall = &text.GoTextFace{Source: source, Size: 10}
		g.fontLoaded = true
		fmt.Println("字体加载成功:", p)
		return
	}
	fmt.Println("警告:未找到系统字体,文本将不显示。")
}
