package render

import (
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

const spriteScale = 3.0

type PixelRenderer struct {
	sprites *SpriteSheet
}

func NewPixelRenderer() *PixelRenderer {
	return &PixelRenderer{sprites: GenerateSprites()}
}

func (r *PixelRenderer) Mode() string { return "pixel" }

func (r *PixelRenderer) Draw(target any, st AnimState) {
	screen, ok := target.(*ebiten.Image)
	if !ok {
		return
	}

	sprite := r.sprites.GetFrame(st.LifeStage, st.Behavior, st.Frame)
	t := ComputeTransform(st)

	sw := float64(sprite.Bounds().Dx())
	sh := float64(sprite.Bounds().Dy())

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-sw/2, -sh/2)
	op.GeoM.Scale(t.ScaleX*spriteScale, t.ScaleY*spriteScale)
	op.GeoM.Rotate(t.Rotation)

	winW, winH := WindowSize()
	op.GeoM.Translate(
		float64(winW)/2+t.OffsetX*spriteScale,
		float64(winH)/2+t.OffsetY*spriteScale+10,
	)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(sprite, op)

	if gear, ok := r.sprites.gear[st.Faction]; ok && st.Transition > 0 {
		gop := &ebiten.DrawImageOptions{}
		gop.GeoM = op.GeoM
		gop.Filter = ebiten.FilterNearest
		gop.ColorScale.ScaleAlpha(float32(st.Transition))
		screen.DrawImage(gear, gop)
	}
}

func (r *PixelRenderer) GetIcon(name string) *ebiten.Image {
	if ico, ok := r.sprites.icons[name]; ok {
		return ico
	}
	return nil
}

// ---------------------------------------------------------------------------
// CustomRenderer — 用户给一张图就能当宠物(方案 A 程序化动画)
// ---------------------------------------------------------------------------

type CustomRenderer struct {
	sprite    *ebiten.Image
	applyGear bool
	gear      map[string]*ebiten.Image
}

func NewCustomRenderer(path string, applyGear bool) *CustomRenderer {
	cr := &CustomRenderer{applyGear: applyGear}

	if img, err := loadAndProcess(path); err == nil {
		cr.sprite = ebiten.NewImageFromImage(img)
	} else {
		cr.sprite = ebiten.NewImage(32, 32)
		cr.sprite.Fill(color.RGBA{0xCC, 0xCC, 0xCC, 0xFF})
	}

	if applyGear {
		ss := GenerateSprites()
		cr.gear = ss.gear
	}
	return cr
}

func (r *CustomRenderer) Mode() string { return "custom" }

func (r *CustomRenderer) Draw(target any, st AnimState) {
	screen, ok := target.(*ebiten.Image)
	if !ok {
		return
	}

	t := ComputeTransform(st)
	sw := float64(r.sprite.Bounds().Dx())
	sh := float64(r.sprite.Bounds().Dy())
	scale := 96.0 / max(sw, sh)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(-sw/2, -sh/2)
	op.GeoM.Scale(t.ScaleX*scale, t.ScaleY*scale)
	op.GeoM.Rotate(t.Rotation)

	winW, winH := WindowSize()
	op.GeoM.Translate(
		float64(winW)/2+t.OffsetX*scale,
		float64(winH)/2+t.OffsetY*scale+10,
	)
	op.Filter = ebiten.FilterNearest
	screen.DrawImage(r.sprite, op)

	if r.applyGear && r.gear != nil {
		if gear, ok := r.gear[st.Faction]; ok && st.Transition > 0 {
			gop := &ebiten.DrawImageOptions{}
			gop.GeoM = op.GeoM
			gop.Filter = ebiten.FilterNearest
			gop.ColorScale.ScaleAlpha(float32(st.Transition))
			screen.DrawImage(gear, gop)
		}
	}
}

// ---------------------------------------------------------------------------
// 图片加载 + 自动抠背景 + 归一化
// ---------------------------------------------------------------------------

func loadAndProcess(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	cleaned := removeBackground(src)
	return resizeNearest(cleaned, 32, 32), nil
}

func removeBackground(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	cr, cg, cb, _ := src.At(b.Min.X, b.Min.Y).RGBA()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, b2, a := src.At(x, y).RGBA()
			if a < 0x8000 {
				continue
			}
			if colorClose(r, g, b2, cr, cg, cb) {
				continue
			}
			dst.Set(x, y, src.At(x, y))
		}
	}
	return dst
}

func colorClose(r1, g1, b1, r2, g2, b2 uint32) bool {
	const threshold = 0x1800
	return absDiff(r1, r2) < threshold && absDiff(g1, g2) < threshold && absDiff(b1, b2) < threshold
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

func resizeNearest(src image.Image, w, h int) *image.RGBA {
	sb := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx := sb.Min.X + x*sb.Dx()/w
			sy := sb.Min.Y + y*sb.Dy()/h
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
