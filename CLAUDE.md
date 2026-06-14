# CLAUDE.md — 桌面电子宠物开发指南

> 给 Claude Code 的工作指南。项目已**功能完整、可日常使用**。
> 核心系统（养成/互动/渲染/备份/i18n）均已实现并验证。

---

## 一、这是什么

一款**桌面电子宠物**：透明置顶小窗，在屏幕上走动，像儿时的拓麻歌子一样养成。
单二进制，跨 Windows / macOS / Linux。

**技术栈**：Go + Ebitengine(`github.com/hajimehoshi/ebiten/v2`)。
选 Ebitengine 因为它三平台原生、像素渲染（无插值）是默认行为、透明置顶窗口 API 齐全。

**设计哲学**：和拓麻歌子一脉相承 —— 状态衰减、离线结算、进化分支。
不是聊天机器人套皮，核心永远是确定性状态机，断网也能养。

---

## 二、核心设计铁律（改代码时必须守住）

1. **性格是唯一真相源**。七轴性格向量（`pet.Personality`）派生出行为、台词、进化。
   动作、台词库、LLM 提示词三者都读同一份性格，所以无论哪种对话引擎，
   这只宠物的脾气都一致、可识别。

2. **本性出生定死，只能养不能改**。性格只通过长期养育**极缓慢漂移**（`pet/drift.go`，
   `driftStep=0.003`，要几十次互动才看得出变化），**绝不能被用户一句话/一个设置直接改写**。

3. **宠物会拒绝你**。百分百服从的是工具不是宠物。心情差不吃饭、装睡、闹脾气
   （`pet/interaction.go` 里的拒绝逻辑）是生命感的来源。

4. **讨喜 ≠ 有性格**。有缺点的宠物才鲜活。性格是**光谱**，每只随机落在某处。

5. **离线必须能活，核心不依赖网络**。LLM 和 GitHub 备份都是**可选增强**，
   留空即优雅降级（RuleBrain / 仅本地存档）。

6. **萌系审美护栏**。圆润、对称、大眼、柔和明快色板（婴儿图式 baby schema）。
   **禁止**恐怖元素。**恶魔阵营走"调皮"而非"恐怖"**。

7. **低打扰**。一天最多主动找用户 2~3 次（`pet.ProactiveLimiter`）。
   **仅在桌面状态显示**——用户打开任何应用窗口时自动隐藏，回到桌面才重新出现。
   全屏应用/游戏时自动隐藏，可一键收进托盘。

---

## 三、目录结构与模块状态

```
pixelpet/
├── main.go              ✅ 入口：加载/恢复/孵化三级回退 + 启动流程
├── loop.go              ✅ 无图形演示循环（headless demo）
├── go.mod               ✅ 模块定义 + Ebitengine v2.9.9
├── pet/
│   ├── types.go         ✅ SaveData 完整存档结构（唯一真相源）
│   ├── state.go         ✅ 状态衰减 + 离线结算（30分钟分步）+ 阵营转化
│   ├── birth.go         ✅ 孵化：性格种子 + 怪癖随机 + HasQuirk
│   ├── drift.go         ✅ 性格缓慢漂移 + 进化形态判定
│   ├── interaction.go   ✅ 喂/玩/清/治/安慰/睡 + 拒绝逻辑 + 食物细分
│   ├── behavior.go      ✅ 行为状态机 + 主动限频 + 死亡状态
│   ├── state_test.go    ✅ 数值校准测试
│   ├── interaction_test.go ✅ 交互逻辑测试
│   ├── behavior_test.go ✅ 行为状态机测试
│   ├── birth_test.go    ✅ 孵化系统测试
│   └── drift_test.go    ✅ 性格漂移 + 进化测试
├── brain/
│   ├── brain.go         ✅ Brain 接口 + 性格→语气映射 + 人设描述
│   ├── rulebrain.go     ✅ 默认台词库（按语气分组，断网可用）
│   └── llmbrain.go      ✅ 可选 LLM（OpenAI 兼容，超时回退 RuleBrain）
├── render/
│   ├── renderer.go      ✅ 渲染接口 + 行为→动画映射
│   ├── sprites.go       ✅ 程序化 sprite 生成（4阶段×9行为 + 墓碑 + 阵营配饰）
│   ├── pixel_ebiten.go  ✅ 像素渲染 + 自定义图渲染（自动抠背景+归一化）
│   ├── window_ebiten.go ✅ Ebitengine 窗口（透明/拖拽/弹跳/菜单/托盘/死亡/桌面专属显示）
│   ├── procanim.go      ✅ 程序化动画数学（idle/walk/sleep/sick/drag/dead）
│   └── ascii.go         ✅ ASCII 渲染器
├── locale/
│   ├── locale.go        ✅ i18n 引擎（UI + 台词 + 深夜台词，fallback 英文）
│   ├── zh.go            ✅ 中文语言包（~180 条台词 + 完整 UI）
│   └── en.go            ✅ 英文语言包
├── editor/
│   ├── editor.go        ✅ 像素编辑器 HTTP 服务
│   └── page.html        ✅ 编辑器 Web UI（画笔/橡皮/填充/模板/预览）
├── platform/
│   ├── platform_windows.go ✅ 空闲检测 + 全屏检测 + 桌面状态检测 + 语言检测
│   ├── platform_darwin.go  ✅ macOS 空闲检测（CGO）
│   ├── platform_linux.go   ✅ Linux 空闲检测（CGO + X11）
│   ├── platform_other.go   ✅ 通用 stub
│   ├── tray_windows.go     ✅ Win32 系统托盘（显隐/退出/tooltip）
│   └── tray_other.go       ✅ 托盘 stub
└── backup/
    ├── local.go         ✅ 本地存档（三平台路径，原子写入）
    ├── github.go        ✅ GitHub 每日备份 + 跨设备恢复
    └── config.go        ✅ 配置加载（自动语言检测）
```

---

## 四、已完成功能清单

### 核心养成
- 从蛋孵化 → 幼体 → 成长期 → 成体（年龄实时推进，连续运行也会成长）
- 七轴性格随机 + 12 种怪癖
- 天使/恶魔/混沌阵营 + 进化形态（seraph/fallen/imp/softie_demon/chaos）
- 状态衰减 + 离线结算（30 分钟分步，避免积分误差）
- 死亡流程：墓碑 sprite + 告别台词 + 墓园记录 + 存档

### 互动系统
- 7 种交互动作（喂食/零食/玩耍/清洁/睡觉/治疗/安慰）
- 3 种食物（肉类/蔬菜/甜品）+ 挑食怪癖触发
- 拒绝逻辑（太饱/太累/高冷/夜猫子）
- ~180 条台词 × 9 种语气 × 6 种触发 + 深夜台词

### 桌面集成
- Ebitengine 透明无边框置顶窗口
- 拖拽 + 松手重力弹跳（EaseOutBounce）
- 点击交互菜单 + 状态栏 + 右键退出
- 三平台空闲检测（Win32/macOS/Linux）
- **桌面专属显示**：仅在桌面状态出现，打开任何应用窗口自动隐藏，回到桌面自动回来
- 全屏应用自动隐藏（仅检测真正全屏窗口，排除最大化窗口）
- Windows 系统托盘（trayHidden 与 autoHidden 独立控制）
- 自动存档（5 分钟间隔）

### 国际化
- 中英双语完整覆盖（UI + 台词 + LLM 提示词 + 离线消息）
- 自动检测系统语言（Windows: GetUserDefaultUILanguage）

### 备份
- 本地存档（三平台路径，0600 权限）
- GitHub 私有仓库每日备份，commit 历史 = 成长日记
- 跨设备自动恢复

---

## 五、可继续完善的方向

以下都是可选增强，当前版本已经是可用的完整产品。

### 内容丰富度
- 更多台词变体（当前每个 trigger×tone 约 3~5 条，可扩充到 10+）
- 用 Aseprite 画精细 sprite 替代程序化生成
- 更多怪癖类型和交互效果

### 平台完善
- macOS/Linux 全屏应用检测（当前返回 false）
- macOS `LSUIElement` 不占 Dock
- Linux Wayland 降级处理
- macOS/Linux 系统托盘

### 游戏性
- 更多食物类型 + 怪癖联动
- 小游戏交互（追逐鼠标、躲猫猫）
- 成就系统
- 多宠物同时养

---

## 六、构建与验证

```bash
# 开发验证
go build ./...   # 编译
go vet ./...     # 静态检查
go test ./pet/   # 单元测试

# 无图形演示
go run . --hatch --faction=demon --name=小恶魔 --headless --ticks=5

# 桌面宠物
go run . --hatch --name=小天使

# 像素编辑器
go run . --editor

# 构建二进制
go build -o pixelpet.exe .  # Windows
go build -o pixelpet .      # macOS/Linux (需 CGO)
```

---

## 七、配置

位置：`os.UserConfigDir()/pixelpet/config.json`。**token 绝不进二进制。**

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
    "token": "ghp_xxxxxxxxxxxx",
    "branch": "main"
  }
}
```

- `lang` 不填 → 自动检测系统语言
- `llm` 删掉或 `base_url` 留空 → RuleBrain（默认，离线）
- `github.enabled: false` → 仅本地存档
