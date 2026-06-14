# PixelPet — 桌面电子宠物

透明置顶小窗，在屏幕上走动。像拓麻歌子一样养成，像真的生物一样有脾气。

单二进制，跑在 **Windows / macOS / Linux**。

## 运行

```bash
# 桌面宠物（Ebitengine 透明窗口）
go run . --hatch --name=小天使

# 恶魔阵营
go run . --hatch --faction=demon --name=小恶魔

# 像素编辑器（浏览器中画你的宠物）
go run . --editor

# 无图形演示（验证逻辑）
go run . --hatch --sprite=ascii --ticks=6 --headless
```

界面语言自动跟随系统（中文 Windows → 中文界面，其余 → 英文），也可在 `config.json` 手动指定 `"lang": "zh"` 或 `"lang": "en"`。

## 功能

**养成**
- 从蛋孵化，经历幼体 → 成长期 → 成体（连续运行也会成长）
- 七轴性格随机生成 + 12 种怪癖，每只独一无二
- 天使 / 恶魔阵营，可叛变，反复切换解锁混沌形态
- 性格只能通过长期养育极缓慢漂移，不能被直接改写
- 离线继续生活：关机两天回来，它会饿、会脏、会闹脾气
- 宠物会死：长期忽视健康归零，显示墓碑 + 告别台词，记入墓园

**互动**
- 喂食（肉类 / 蔬菜 / 甜品）、玩耍、清洁、治疗、安慰、睡觉
- 宠物会拒绝你：心情差不吃饭、太累不想玩、装睡、闹脾气
- ~180 条台词，9 种性格语气 × 6 种触发场景全覆盖
- 可选接入 LLM（OpenAI 兼容 / 本地 Ollama），离线自动降级为内置台词
- 中英双语台词库，自动匹配系统语言

**桌面集成**
- 透明无边框置顶窗口，走动 = 移动窗口
- 拖拽宠物 + 松手重力弹跳
- 键鼠空闲检测：你离开它睡觉，你回来它抬头
- **桌面专属显示**：仅在桌面状态出现，打开任何应用窗口时自动隐藏，回到桌面自动回来——绝不打扰你工作
- 全屏应用自动隐藏：玩游戏 / 看视频时不打扰（仅检测真正全屏窗口，不误判最大化窗口）
- 系统托盘：左键显隐切换，右键退出
- 深夜提醒你睡觉，一天最多主动找你 3 次

**自定义外形**
- `--editor` 启动浏览器像素编辑器（32×32 画布）
- 画笔 / 橡皮 / 填充 / 取色 / 镜像对称
- 3 个预置模板（圆球、猫咪、史莱姆）
- 实时动画预览，保存后重启宠物即生效
- 也可以直接丢一张 PNG 图：`--sprite=custom --custom=my_pet.png`

**备份**
- 本地存档自动保存（5 分钟）
- GitHub 私有仓库每日备份，commit 历史即成长日记
- 换电脑启动自动从 GitHub 恢复

## 架构

```
pixelpet/
├── main.go              入口：加载/恢复/孵化 + 启动
├── loop.go              无图形演示循环
├── pet/
│   ├── types.go             SaveData 存档结构
│   ├── state.go             状态衰减 + 离线结算（30分钟分步）
│   ├── birth.go             孵化：性格种子 + 怪癖
│   ├── drift.go             性格漂移 + 进化形态判定
│   ├── interaction.go       喂/玩/清/治/安慰 + 拒绝逻辑
│   ├── behavior.go          行为状态机 + 主动限频
│   ├── state_test.go        数值校准测试
│   ├── interaction_test.go  交互逻辑测试（24 cases）
│   ├── behavior_test.go     行为状态机测试（12 cases）
│   ├── birth_test.go        孵化系统测试（9 cases）
│   └── drift_test.go        性格漂移 + 进化测试（19 cases）
├── brain/
│   ├── brain.go         Brain 接口 + 性格→语气映射
│   ├── rulebrain.go     内置台词库（180条，离线可用）
│   └── llmbrain.go      LLM 对话（OpenAI 兼容，超时回退）
├── render/
│   ├── renderer.go      渲染接口 + 行为→动画映射
│   ├── sprites.go       程序化 sprite 生成（4阶段×9行为 + 墓碑）
│   ├── pixel_ebiten.go  像素渲染 + 自定义图渲染
│   ├── window_ebiten.go Ebitengine 窗口（透明/拖拽/菜单/托盘/死亡）
│   ├── procanim.go      程序化动画数学
│   └── ascii.go         ASCII 渲染器
├── locale/
│   ├── locale.go        i18n 引擎（UI + 台词 + 深夜台词）
│   ├── zh.go            中文语言包
│   └── en.go            英文语言包
├── editor/
│   ├── editor.go        像素编辑器 HTTP 服务
│   └── page.html        编辑器 Web UI
├── platform/
│   ├── platform_windows.go  空闲 + 全屏 + 桌面检测 + 语言检测
│   ├── platform_darwin.go   macOS 空闲检测（CGO）
│   ├── platform_linux.go    Linux 空闲检测（CGO + X11）
│   ├── tray_windows.go      Win32 系统托盘
│   └── tray_other.go        托盘 stub
└── backup/
    ├── local.go         本地存档（原子写入）
    ├── github.go        GitHub 每日备份 + 跨设备恢复
    └── config.go        配置加载（自动语言检测）
```

## 配置

位置：`os.UserConfigDir()/pixelpet/config.json`

```json
{
  "lang": "zh",
  "llm": {
    "base_url": "http://localhost:11434/v1",
    "model": "qwen2.5:3b",
    "max_tokens": 100,
    "timeout_ms": 3000
  },
  "github": {
    "enabled": true,
    "owner": "your-username",
    "repo": "my-pet-backup",
    "path": "save.json",
    "token": "ghp_xxxx",
    "branch": "main"
  }
}
```

- `lang` 不填 → 自动检测系统语言（中文 Windows → `zh`，其余 → `en`）
- `llm` 删掉或 `base_url` 留空 → 用内置台词库（默认）
- 本地 LLM：`base_url` 指向 Ollama，`api_key` 留空
- `github.enabled: false` → 仅本地存档

## 构建

```bash
# Windows
go build -o pixelpet.exe .

# macOS / Linux（需要 CGO，Ebitengine 依赖系统图形库）
go build -o pixelpet .
```

Linux 额外依赖：`libxss-dev`（空闲检测）、`libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev`（Ebitengine）。

## 技术栈

- **Go** + [Ebitengine](https://ebitengine.org/)：像素渲染，透明置顶窗口，三平台原生
- **Win32 API**：`GetLastInputInfo`（空闲检测）、`GetForegroundWindow` + `GetWindowLong`（全屏检测）、`GetClassName` + `GetWindowText`（桌面状态检测）、`Shell_NotifyIcon`（托盘）、`GetUserDefaultUILanguage`（语言检测）
- **macOS**：`CGEventSourceSecondsSinceLastEventType`（空闲检测）
- **Linux/X11**：`XScreenSaverQueryInfo`（空闲检测）

## 许可

Apache License 2.0
