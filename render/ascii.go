package render

import (
	"fmt"
	"strings"
)

// ============================================================================
// ASCIIRenderer —— 块字符宠物,终端极客风。
//
// 资源格式是纯文本(记事本可改),和"记事本能编辑"的偏好一致:
// 每个动画帧就是一个字符矩阵,改表情不用开图像编辑器。
//
// 这里内置程序化生成的占位字符宠物,确保骨架开箱即跑,
// 之后可替换成 assets/sprites/*.txt 里手写的字符画。
// ============================================================================

type ASCIIRenderer struct{}

func NewASCIIRenderer() *ASCIIRenderer { return &ASCIIRenderer{} }

func (r *ASCIIRenderer) Mode() string { return "ascii" }

// 占位字符宠物:不同行为不同帧。圆润对称,即使字符也走萌系(避免尖锐扭曲)。
var asciiFrames = map[string][]string{
	"idle": {
		" ╭───╮ \n │o o│ \n │ ▿ │ \n ╰───╯ ",
		" ╭───╮ \n │- -│ \n │ ▿ │ \n ╰───╯ ", // 眨眼帧
	},
	"walk": {
		" ╭───╮ \n │o o│ \n │ ▿ │ \n ╰╮─╭╯ ",
		" ╭───╮ \n │o o│ \n │ ▿ │ \n ╰─╮╭─╯",
	},
	"sleep": {
		" ╭───╮ \n │- -│ \n │ ‿ │ \n ╰───╯ ",
	},
	"sick": {
		" ╭───╮ \n │x x│ \n │ ︵ │ \n ╰───╯ ",
	},
	"eat": {
		" ╭───╮ \n │^ ^│ \n │ ◡ │ \n ╰───╯ ",
	},
}

// 阵营配饰(叠加在头顶/身侧),保持可爱不恐怖
var asciiGear = map[string]string{
	"angel": " ◜◝ ",  // 光环
	"demon": " ʌ ʌ ", // 小角
	"chaos": " ◜ʌ◝ ",
}

func (r *ASCIIRenderer) Draw(target any, st AnimState) {
	frames, ok := asciiFrames[st.Behavior]
	if !ok {
		frames = asciiFrames["idle"]
	}
	frame := frames[st.Frame%len(frames)]

	var b strings.Builder
	// 阵营配饰
	if gear, ok := asciiGear[st.Faction]; ok {
		b.WriteString(gear + "\n")
	}
	// 宠物本体(走路时按朝向翻转留作 TODO,字符翻转较复杂)
	b.WriteString(frame)
	// 状态叠加图标
	b.WriteString("\n")
	if st.ShowZzz {
		b.WriteString(" z Z ")
	}
	if st.ShowSweat {
		b.WriteString(" ; ")
	}
	if st.ShowHeart {
		b.WriteString(" ♥ ")
	}
	for i := 0; i < st.ShowPoop; i++ {
		b.WriteString(" ● ")
	}

	// target 在真实实现中是字符 canvas;占位实现直接打印,便于无图形调试。
	if w, ok := target.(*strings.Builder); ok {
		w.WriteString(b.String())
		return
	}
	if st.Bubble != "" {
		fmt.Printf("[%s] %s\n", st.Bubble, b.String())
	} else {
		fmt.Println(b.String())
	}
}

// RenderToString 便于测试:把当前帧渲染成字符串。
func (r *ASCIIRenderer) RenderToString(st AnimState) string {
	var sb strings.Builder
	r.Draw(&sb, st)
	return sb.String()
}
