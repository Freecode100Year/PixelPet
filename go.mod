module pixelpet

go 1.24.0

// 桌面电子宠物 - 单二进制,三平台(Windows/macOS/Linux)
//
// 依赖说明:
//   github.com/hajimehoshi/ebiten/v2  -- 像素 2D 引擎,透明置顶窗口
//
// 安装依赖(在有网络的开发机上):
//   go get github.com/hajimehoshi/ebiten/v2@latest
//   go mod tidy
//
// 本骨架中渲染层用占位实现,确保无依赖也能编译通过核心逻辑。
// 接入 Ebitengine 时,把 render/window_stub.go 换成 render/window_ebiten.go。

require github.com/hajimehoshi/ebiten/v2 v2.9.9

require (
	github.com/ebitengine/gomobile v0.0.0-20250923094054-ea854a63cce1 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.9.0 // indirect
	github.com/go-text/typesetting v0.3.0 // indirect
	github.com/jezek/xgb v1.1.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	golang.org/x/image v0.31.0 // indirect
	golang.org/x/sync v0.17.0 // indirect
	golang.org/x/sys v0.36.0 // indirect
	golang.org/x/text v0.29.0 // indirect
)
