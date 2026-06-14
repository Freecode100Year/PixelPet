package render

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"os"
	"pixelpet/brain"
	"pixelpet/locale"
	"pixelpet/pet"
	"pixelpet/platform"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	winW          = 160
	winH          = 180
	groundMargin  = 60
	walkSpeed     = 0.8
	tickEvery     = time.Second
	autoSaveEvery = 5 * time.Minute
	bubbleDuration = 4.0
)

func WindowSize() (int, int) { return winW, winH }

type menuItem struct {
	labelKey string
	action   string
}

var menuItems = []menuItem{
	{"menu_feed", pet.ActionFeed},
	{"menu_snack", pet.ActionSnack},
	{"menu_play", pet.ActionPlay},
	{"menu_clean", pet.ActionClean},
	{"menu_sleep", pet.ActionSleep},
	{"menu_heal", pet.ActionHeal},
	{"menu_comfort", pet.ActionComfort},
}

type foodChoice struct {
	labelKey string
	foodID   string
}

var foodChoices = []foodChoice{
	{"food_meat", "meat"},
	{"food_veggie", "veggie"},
	{"food_sweet", "sweet"},
}

type Game struct {
	save     *pet.SaveData
	mind     brain.Brain
	renderer Renderer
	behavior *pet.Behavior
	limiter  *pet.ProactiveLimiter
	onSave   func(*pet.SaveData)

	winX, winY       float64
	screenW, screenH int
	phase            float64
	lastTick         time.Time
	lastAutoSave     time.Time
	rng              *rand.Rand

	dragging   bool
	dragStartX int
	dragStartY int
	dragMoved  bool

	falling      bool
	fallFrom     float64
	fallTarget   float64
	fallProgress float64

	menuOpen     bool
	feedMenuOpen bool
	ctxMenuOpen  bool
	wantQuit     bool
	hidden       bool
	trayHidden   bool
	deathHandled bool
	bubble       string
	bubbleTimer  float64

	trayEvents <-chan platform.TrayEvent

	fontFace  *text.GoTextFace
	fontSmall *text.GoTextFace
	fontLoaded bool
}

func RunWindow(save *pet.SaveData, mind brain.Brain, renderer Renderer, onSave func(*pet.SaveData)) error {
	now := time.Now()
	seed := now.UnixNano()

	g := &Game{
		save:         save,
		mind:         mind,
		renderer:     renderer,
		behavior:     pet.NewBehavior(seed),
		limiter:      pet.NewProactiveLimiter(3),
		onSave:       onSave,
		rng:          rand.New(rand.NewSource(seed)),
		lastTick:     now,
		lastAutoSave: now,
	}

	if !save.Stats.Alive {
		g.deathHandled = true
		g.behavior.Current = pet.BehaviorDead
		g.bubble = locale.T("death_farewell")
		g.bubbleTimer = 30
	}

	g.loadFont()

	tip := fmt.Sprintf("PixelPet — %s", save.Identity.Name)
	g.trayEvents = platform.RunTray(tip)

	ebiten.SetWindowDecorated(false)
	ebiten.SetWindowFloating(true)
	ebiten.SetWindowSize(winW, winH)
	ebiten.SetWindowTitle("PixelPet")
	ebiten.SetWindowMousePassthrough(false)

	m := ebiten.Monitor()
	g.screenW, g.screenH = m.Size()
	g.winX = float64(g.screenW)/2 - float64(winW)/2
	g.fallTarget = float64(g.screenH) - float64(winH) - groundMargin
	g.winY = g.fallTarget

	ebiten.SetWindowPosition(int(g.winX), int(g.winY))

	op := &ebiten.RunGameOptions{}
	op.ScreenTransparent = true
	err := ebiten.RunGameWithOptions(g, op)
	platform.StopTray()
	return err
}

func (g *Game) Update() error {
	if g.wantQuit {
		return ebiten.Termination
	}

	select {
	case ev := <-g.trayEvents:
		switch ev {
		case platform.TrayToggle:
			g.trayHidden = !g.trayHidden
		case platform.TrayQuit:
			g.save.LastSeen = time.Now()
			if g.onSave != nil {
				g.onSave(g.save)
			}
			g.wantQuit = true
		}
		return nil
	default:
	}

	now := time.Now()

	shouldHide := g.trayHidden || platform.IsFullscreen() || !platform.IsDesktopShowing()
	if shouldHide && !g.hidden {
		g.hidden = true
		ebiten.SetWindowPosition(-winW*2, -winH*2)
	} else if !shouldHide && g.hidden {
		g.hidden = false
		ebiten.SetWindowPosition(int(g.winX), int(g.winY))
	}
	if g.hidden {
		return nil
	}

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

		realAge := int(now.Sub(g.save.Birthday).Hours() / 24)
		if realAge > g.save.Stats.AgeDays {
			g.save.Stats.AgeDays = realAge
		}

		if !g.save.Stats.Alive {
			if !g.deathHandled {
				g.deathHandled = true
				g.behavior.Current = pet.BehaviorDead
				g.save.Graveyard = append(g.save.Graveyard, pet.Tombstone{
					Name:    g.save.Identity.Name,
					AgeDays: g.save.Stats.AgeDays,
					Faction: g.save.Faction.Alignment,
					DiedAt:  now,
					Epitaph: locale.T("epitaph_default"),
				})
				g.bubble = locale.T("death_farewell")
				g.bubbleTimer = 30
				g.save.LastSeen = now
				if g.onSave != nil {
					g.onSave(g.save)
				}
			}
			return nil
		}

		hour := now.Hour()
		userIdle := platform.IdleSeconds() > 120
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
		platform.UpdateTooltip(fmt.Sprintf("%s — %s%.0f %s%.0f %s%.0f",
			g.save.Identity.Name,
			locale.T("stat_hunger"), g.save.Stats.Hunger,
			locale.T("stat_mood"), g.save.Stats.Mood,
			locale.T("stat_health"), g.save.Stats.Health))
		g.lastAutoSave = now
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	anim := BuildAnimState(g.save, g.behavior.Current, g.behavior.Facing, g.phase, g.bubble)
	g.renderer.Draw(screen, anim)
	g.drawStatusIcons(screen, anim)
	g.drawBubble(screen)
	if g.ctxMenuOpen {
		g.drawCtxMenu(screen)
	} else if g.menuOpen {
		g.drawMenu(screen)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return winW, winH
}

func (g *Game) handleInput() bool {
	mx, my := ebiten.CursorPosition()

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		if g.ctxMenuOpen {
			action := g.hitCtxMenu(mx, my)
			if action == "quit" {
				g.save.LastSeen = time.Now()
				if g.onSave != nil {
					g.onSave(g.save)
				}
				g.wantQuit = true
				return true
			}
			g.ctxMenuOpen = false
		} else {
			g.ctxMenuOpen = true
			g.menuOpen = false
			g.feedMenuOpen = false
		}
		return true
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if g.ctxMenuOpen {
			action := g.hitCtxMenu(mx, my)
			if action == "quit" {
				g.save.LastSeen = time.Now()
				if g.onSave != nil {
					g.onSave(g.save)
				}
				g.wantQuit = true
				return true
			}
			g.ctxMenuOpen = false
			return true
		}
		if g.menuOpen {
			if g.feedMenuOpen {
				foodID := g.hitFoodMenu(mx, my)
				if foodID != "" {
					g.executeAction(pet.ActionFeed, foodID)
					g.feedMenuOpen = false
					g.menuOpen = false
					return true
				}
				g.feedMenuOpen = false
				return true
			}
			action := g.hitMenu(mx, my)
			if action == pet.ActionFeed {
				g.feedMenuOpen = true
				return true
			}
			if action != "" {
				g.executeAction(action, "")
				g.menuOpen = false
				return true
			}
			g.menuOpen = false
			g.feedMenuOpen = false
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
			if g.save.Stats.Alive {
				g.menuOpen = !g.menuOpen
				if !g.menuOpen {
					g.feedMenuOpen = false
				}
			}
			return true
		}
	}
	return false
}

func (g *Game) executeAction(action, foodID string) {
	result := g.save.Interact(action, foodID)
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
	if msg == "" || msg == "..." {
		return
	}
	g.bubble = msg
	g.bubbleTimer = bubbleDuration
}

const (
	menuX            = 4
	menuItemW        = 50
	menuItemH        = 18
	menuGap          = 2
	barStartY        = 4
	barH             = 8
	barGap           = 2
	barLabelW        = 30
	barW             = 90
	statusBarsHeight = barStartY + 5*(barH+barGap)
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
	vector.DrawFilledRect(screen, 0, 0, float32(winW), float32(winH), color.RGBA{0, 0, 0, 0x60}, false)
	g.drawStatusBars(screen)

	baseY := statusBarsHeight + 4

	if g.feedMenuOpen {
		fw := float32(menuItemW*2 + menuGap)
		for i, fc := range foodChoices {
			x := float32(menuX)
			y := float32(baseY + i*(menuItemH+menuGap))
			ci := i % len(menuColors)
			vector.DrawFilledRect(screen, x, y, fw, float32(menuItemH), menuColors[ci], false)
			vector.StrokeRect(screen, x, y, fw, float32(menuItemH), 1, colOutline, false)
			if g.fontSmall != nil {
				op := &text.DrawOptions{}
				op.GeoM.Translate(float64(x)+4, float64(y)+2)
				op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
				text.Draw(screen, locale.T(fc.labelKey), g.fontSmall, op)
			}
		}
		return
	}

	cols := 2
	for i, item := range menuItems {
		col := i % cols
		row := i / cols
		x := float32(menuX + col*(menuItemW+menuGap))
		y := float32(baseY + row*(menuItemH+menuGap))
		ci := i % len(menuColors)
		vector.DrawFilledRect(screen, x, y, float32(menuItemW), float32(menuItemH), menuColors[ci], false)
		vector.StrokeRect(screen, x, y, float32(menuItemW), float32(menuItemH), 1, colOutline, false)
		if g.fontSmall != nil {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(x)+4, float64(y)+2)
			op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
			text.Draw(screen, locale.T(item.labelKey), g.fontSmall, op)
		}
	}
}

func (g *Game) drawStatusBars(screen *ebiten.Image) {
	type bar struct {
		labelKey string
		value    float64
		col      color.RGBA
	}
	bars := []bar{
		{"stat_hunger", g.save.Stats.Hunger, color.RGBA{0xFF, 0xA0, 0x60, 0xFF}},
		{"stat_mood", g.save.Stats.Mood, color.RGBA{0xFF, 0xD7, 0x00, 0xFF}},
		{"stat_health", g.save.Stats.Health, color.RGBA{0xFF, 0x60, 0x60, 0xFF}},
		{"stat_energy", g.save.Stats.Energy, color.RGBA{0x60, 0xD0, 0xFF, 0xFF}},
		{"stat_clean", g.save.Stats.Cleanline, color.RGBA{0x80, 0xFF, 0x80, 0xFF}},
	}
	bx := float32(menuX) + float32(barLabelW) + 2
	for i, b := range bars {
		y := float32(barStartY + i*(barH+barGap))
		if g.fontSmall != nil {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(menuX), float64(y)-1)
			op.ColorScale.ScaleWithColor(color.RGBA{0xFF, 0xFF, 0xFF, 0xDD})
			text.Draw(screen, locale.T(b.labelKey), g.fontSmall, op)
		}
		vector.DrawFilledRect(screen, bx, y, float32(barW), float32(barH), color.RGBA{0x40, 0x40, 0x40, 0xC0}, false)
		fillW := float32(barW) * float32(b.value) / 100
		if fillW < 0 {
			fillW = 0
		}
		if fillW > float32(barW) {
			fillW = float32(barW)
		}
		vector.DrawFilledRect(screen, bx, y, fillW, float32(barH), b.col, false)
		vector.StrokeRect(screen, bx, y, float32(barW), float32(barH), 1, colOutline, false)
	}
}

func (g *Game) hitMenu(mx, my int) string {
	baseY := statusBarsHeight + 4
	cols := 2
	for i, item := range menuItems {
		col := i % cols
		row := i / cols
		x := menuX + col*(menuItemW+menuGap)
		y := baseY + row*(menuItemH+menuGap)
		if mx >= x && mx < x+menuItemW && my >= y && my < y+menuItemH {
			return item.action
		}
	}
	return ""
}

func (g *Game) hitFoodMenu(mx, my int) string {
	baseY := statusBarsHeight + 4
	w := menuItemW*2 + menuGap
	for i, fc := range foodChoices {
		x := menuX
		y := baseY + i*(menuItemH+menuGap)
		if mx >= x && mx < x+w && my >= y && my < y+menuItemH {
			return fc.foodID
		}
	}
	return ""
}

type ctxItem struct {
	labelKey string
	action   string
}

var ctxItems = []ctxItem{
	{"ctx_quit", "quit"},
}

func (g *Game) drawCtxMenu(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, float32(winW), float32(winH), color.RGBA{0, 0, 0, 0x40}, false)
	iw := float32(60)
	ih := float32(20)
	sx := float32(winW)/2 - iw/2
	sy := float32(winH)/2 - float32(len(ctxItems))*ih/2
	for i, item := range ctxItems {
		y := sy + float32(i)*(ih+2)
		vector.DrawFilledRect(screen, sx, y, iw, ih, color.RGBA{0xFF, 0x80, 0x80, 0xE0}, false)
		vector.StrokeRect(screen, sx, y, iw, ih, 1, colOutline, false)
		if g.fontSmall != nil {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(sx)+4, float64(y)+3)
			op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
			text.Draw(screen, locale.T(item.labelKey), g.fontSmall, op)
		}
	}
}

func (g *Game) hitCtxMenu(mx, my int) string {
	iw := 60
	ih := 20
	sx := winW/2 - iw/2
	sy := winH/2 - len(ctxItems)*ih/2
	for i, item := range ctxItems {
		y := sy + i*(ih+2)
		if mx >= sx && mx < sx+iw && my >= y && my < y+ih {
			return item.action
		}
	}
	return ""
}

func (g *Game) drawBubble(screen *ebiten.Image) {
	if g.bubble == "" {
		return
	}
	lines := wrapText(g.bubble, 12)
	if len(lines) > 3 {
		lines[2] = string([]rune(lines[2])[:len([]rune(lines[2]))-1]) + "..."
		lines = lines[:3]
	}
	lineH := 14.0
	bh := float32(8 + len(lines)*int(lineH))
	bx := float32(8)
	by := float32(winH) - bh - 6
	bw := float32(winW - 16)
	vector.DrawFilledRect(screen, bx, by, bw, bh, color.RGBA{0xFF, 0xFF, 0xFF, 0xDD}, false)
	vector.StrokeRect(screen, bx, by, bw, bh, 1, colOutline, false)

	if g.fontFace != nil {
		for i, line := range lines {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(bx)+4, float64(by)+4+float64(i)*lineH)
			op.ColorScale.ScaleWithColor(color.RGBA{0x33, 0x22, 0x11, 0xFF})
			text.Draw(screen, line, g.fontFace, op)
		}
	}
}

func wrapText(s string, maxWidth int) []string {
	runes := []rune(s)
	var lines []string
	for len(runes) > 0 {
		w := 0
		n := 0
		for n < len(runes) {
			cw := 1
			if runeWidth(runes[n]) == 2 {
				cw = 2
			}
			if w+cw > maxWidth {
				break
			}
			w += cw
			n++
		}
		if n == 0 {
			n = 1
		}
		lines = append(lines, string(runes[:n]))
		runes = runes[n:]
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

func runeWidth(r rune) int {
	if r >= 0x1100 &&
		(r <= 0x115F || r == 0x2329 || r == 0x232A ||
			(r >= 0x2E80 && r <= 0x303E) ||
			(r >= 0x3040 && r <= 0x33BF) ||
			(r >= 0x3400 && r <= 0x4DBF) ||
			(r >= 0x4E00 && r <= 0xA4CF) ||
			(r >= 0xA960 && r <= 0xA97C) ||
			(r >= 0xAC00 && r <= 0xD7A3) ||
			(r >= 0xF900 && r <= 0xFAFF) ||
			(r >= 0xFE30 && r <= 0xFE6F) ||
			(r >= 0xFF01 && r <= 0xFF60) ||
			(r >= 0xFFE0 && r <= 0xFFE6) ||
			(r >= 0x20000 && r <= 0x2FFFD) ||
			(r >= 0x30000 && r <= 0x3FFFD)) {
		return 2
	}
	return 1
}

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
		fmt.Println("font loaded:", p)
		return
	}
	fmt.Println("warning: no system font found, text will not display.")
}
