# CLAUDE.md — 桌面电子宠物开发任务文件

> 给 Claude Code 的工作指南。这个骨架**已编译通过、能跑起来**(无图形演示循环),
> 核心系统都已实现并验证。你的工作是把它从"会心跳的骨架"变成"真正在桌面上活着的宠物"。

---

## 一、这是什么

一款**桌面电子宠物**:透明置顶小窗,在屏幕上走动,像儿时的拓麻歌子一样养成。
单二进制,跨 Windows / macOS / Linux。

**技术栈**:Go + Ebitengine(`github.com/hajimehoshi/ebiten/v2`)。
选 Ebitengine 因为它三平台原生、像素渲染(无插值)是默认行为、透明置顶窗口 API 齐全。

**设计哲学**:和拓麻歌子一脉相承 —— 状态衰减、离线结算、进化分支。
不是聊天机器人套皮,核心永远是确定性状态机,断网也能养。

---

## 二、核心设计铁律(改代码时必须守住)

这些原则贯穿整个架构,违反任何一条都会让宠物"失去灵魂"。

1. **性格是唯一真相源**。七轴性格向量(`pet.Personality`)派生出行为、台词、进化。
   动作、台词库、LLM 提示词三者都读同一份性格,所以无论哪种对话引擎,
   这只宠物的脾气都一致、可识别。

2. **本性出生定死,只能养不能改**。性格只通过长期养育**极缓慢漂移**(`pet/drift.go`,
   `driftStep=0.003`,要几十次互动才看得出变化),**绝不能被用户一句话/一个设置直接改写**。
   否则宠物退化成谄媚工具,失去稳定自我。**"外衣随你换(性别/阵营/皮肤),内核要养(性格)。"**

3. **宠物会拒绝你**。百分百服从的是工具不是宠物。心情差不吃饭、装睡、闹脾气
   (`pet/interaction.go` 里的拒绝逻辑)是生命感的来源。

4. **讨喜 ≠ 有性格**。不要让所有宠物都善良体贴。有缺点的宠物才鲜活。
   性格是**光谱**,每只随机落在某处 —— 有的接近理想型,有的是小恶魔。

5. **离线必须能活,核心不依赖网络**。LLM 和 GitHub 备份都是**可选增强**,
   留空即优雅降级(RuleBrain / 仅本地存档)。

6. **萌系审美护栏**。圆润、对称、大眼、柔和明快色板(婴儿图式 baby schema)。
   **禁止**任何触发本能厌恶/恐惧的元素:尖锐獠牙、密集复眼、虫蛇联想、扭曲残缺、
   病态色(脓黄/灰绿)、恐怖谷。**恶魔阵营走"调皮"而非"恐怖"**(暖橙莓粉 + 小角俏皮坏笑)。

7. **低打扰**。一天最多主动找用户 2~3 次(`pet.ProactiveLimiter`)。
   过度活跃是桌面宠物被卸载的头号原因。全屏应用/游戏时自动隐藏,可一键收进托盘。

---

## 三、目录结构与已完成模块

```
deskpet/
├── main.go              ✅ 入口:加载/恢复/孵化三级回退 + 启动流程
├── loop.go              ✅ 无图形演示循环(待 render.RunWindow 取代)
├── go.mod               ✅ 模块定义(Ebitengine 依赖待 go get)
├── pet/
│   ├── types.go         ✅ SaveData 完整存档结构(唯一真相源)
│   ├── state.go         ✅ 状态衰减 + 离线结算(灵魂)+ 阵营转化
│   ├── birth.go         ✅ 孵化:性格种子 + 怪癖随机
│   ├── drift.go         ✅ 性格缓慢漂移 + 进化形态判定
│   ├── interaction.go   ✅ 喂/玩/清/治/安慰 + 拒绝逻辑
│   └── behavior.go      ✅ 行为状态机 + 主动限频 + 反应延迟
├── brain/
│   ├── brain.go         ✅ Brain 接口 + 性格→语气映射 + 人设描述
│   ├── rulebrain.go     ✅ 默认台词库(按语气分组,断网可用)
│   └── llmbrain.go      ✅ 可选 LLM(OpenAI 兼容,云端/本地 Ollama,超时回退)
├── backup/
│   ├── local.go         ✅ 本地存档(三平台路径,原子写入)
│   ├── github.go        ✅ GitHub 每日备份 + 跨设备恢复
│   └── config.go        ✅ 配置(token 不进二进制,0600 权限)
├── render/
│   ├── renderer.go      ✅ 渲染接口 + 行为→动画映射
│   ├── ascii.go         ✅ ASCII 渲染器(完整可用,文本资源)
│   ├── pixel_stub.go    ⚠️  像素/自定义渲染器【占位】,待接 Ebitengine
│   └── procanim.go      ✅ 程序化动画数学(一张图变会动,纯逻辑可测)
└── assets/sprites/      📁 空,待放入像素 sprite PNG / ASCII 帧文本
```

---

## 四、待办(按优先级)

### P0 — 接入 Ebitengine(让宠物真正出现在桌面)

这是最大的一块。当前 `pixel_stub.go` 是占位,`loop.go` 是无图形模拟。

1. **加依赖**:`go get github.com/hajimehoshi/ebiten/v2@latest && go mod tidy`
   (需要网络;本骨架环境无法联网,故未拉取)

2. **新建 `render/window_ebiten.go`**,实现 `RunWindow(save, mind, renderer, cfg)`:
   - 用 `ebiten.RunGameOptions{ScreenTransparent: true}` 开透明窗口
   - `ebiten.SetWindowDecorated(false)` 无边框
   - `ebiten.SetWindowFloating(true)` 置顶
   - `ebiten.SetWindowSize(160, 128)` 小窗即宠物身体
   - 实现 `Game` 结构体的 `Update()` / `Draw()` / `Layout()`:
     - `Update()`:跑 `save.Stats.Tick()` + `behavior.Update()`(把 loop.go 的心跳逻辑搬过来)
     - `Draw()`:调 `renderer.Draw(screen, animState)`
   - **走动 = 每帧 `ebiten.SetWindowPosition(x, y)` 移动窗口**(不是在窗内移动 sprite)
   - 点击窗口 = 点击宠物,绕开点击穿透难题

3. **实现真正的 `PixelRenderer.Draw`**(替换 stub):
   - `go:embed assets/sprites/*.png` 嵌入资源
   - `ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}` 保证无插值像素放大
   - 用 `render.ComputeTransform(st)` 拿到的 Transform 设置 `GeoM`(浮动/缩放/旋转)
   - 按 `st.Faction` 叠加翅膀/角的 sprite,`st.Transition` 控制渐变透明度
   - 状态图标(便便/汗/Zzz/♥)单独画在宠物周围

4. **实现真正的 `CustomRenderer.Draw`**(方案 A 程序化动画):
   - 加载用户图 → 自动抠背景(识别透明通道或四角同色的纯色背景)→ 尺寸归一化到 32×32(最近邻)
   - 施加 `ComputeTransform` 的程序化动画
   - 这是"用户给一张图就能当宠物"的零门槛体验,**优先于要求用户画精灵表**

### P1 — 数值校准(calibration)✅ 已完成

衰减率与健康系统已校准并通过单元测试(`pet/state_test.go` 全绿):
- 正常每天照顾几次 × 30 天:健康稳定存活 ✅
- 离线 1~2 天回来:饿了、脏了、闹脾气(健康仍 75~80),但**不会死** ✅
- 彻底抛弃约一周:稳态掉血累积致死,**死亡威胁真实存在** ✅

**关键修复**:`state.go` 的 `Tick` 现在把大 dt(离线结算)切成 30 分钟小步长迭代。
之前单次线性应用会把"最终低值"误当成"全程都这么低"积分健康压力,导致离线两天
就被错误饿死。如需重新调参,改 `*DecayPerMin` 常量和健康压力系数,跑 `go test ./pet/` 验证。

### P1 — 交互菜单 UI

点击宠物弹出状态泡 + 交互菜单(喂/玩/铲/睡/治)。Ebitengine 没有现成 UI 库,
可手画按钮或用 `ebitenui`。喂食可细分食物类型(触发挑食怪癖)。

### P2 — 完善内容

- **扩充台词库**:`brain/rulebrain.go` 现有台词是代表性样本,每个(场景×语气)需更多变体
- **画正式 sprite**:`assets/sprites/` 放 Aseprite 画的各生命阶段 × 各行为帧。
  严格遵守萌系护栏。各阵营进化形态见 `pet/drift.go` 的 `EvolutionForm()`
- **键盘空闲检测**:`behavior.Update()` 接收 `userIdle` 参数但当前演示是模拟值。
  三平台真实实现:
  - Windows:`GetLastInputInfo`
  - macOS:`CGEventSourceSecondsSinceLastEventType`
  - Linux/X11:`XScreenSaverQueryInfo`
  封装成 `idle.Seconds() float64`,Wayland 下降级为"窗口失焦"近似
- **全屏应用检测**:别人开会/录屏/玩游戏时自动隐藏宠物
- **托盘图标**:一键收起/调出、免打扰时段设置

### P2 — 离线结算文本顺序

`main.go` 的久别问候 + `loop.go` 首 tick 的状态台词可能同时出现(演示里"你回来得太晚了"
后又冒"吃饭吃饭")。真实版应在宠物已死时跳过常规行为台词,只显示死亡/墓碑流程。

---

## 五、构建与发布

```bash
# 开发运行(无图形演示,验证逻辑)
go run . --hatch --faction=demon --name=小恶魔 --sprite=ascii --ticks=6

# 接入 Ebitengine 后的三平台交叉编译
# Windows(纯 Go,最简单)
GOOS=windows GOARCH=amd64 go build -o deskpet.exe .
# macOS / Linux 需要 CGO(Ebitengine 依赖系统图形库),
# 用 GitHub Actions matrix 在各原生平台出二进制最省心。
```

**已知平台坑**:
- Linux:Wayland 协议不支持窗口置顶 → 实际跑 XWayland 即可
- macOS:注意多桌面 Spaces 下的窗口行为;可能需要 `LSUIElement` 让它不占 Dock
- 所有平台:透明 + 置顶 + 无边框的组合在不同 WM 下表现不同,需实机测试

---

## 六、配置文件示例

位置:`os.UserConfigDir()/deskpet/config.json`(三平台自动)。**token 绝不进二进制。**

```json
{
  "llm": {
    "base_url": "http://localhost:11434/v1",
    "api_key": "",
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
  },
  "max_proactive_per_day": 3
}
```

- `llm` 整个删掉或 `base_url` 留空 → 用 RuleBrain(默认,离线)
- 云端 LLM:`base_url` 指向 OpenAI 兼容端点,填 `api_key`
- 本地 LLM:`base_url=http://localhost:11434/v1`(Ollama),`api_key` 留空,免费离线
- `github.enabled=false` → 仅本地存档

---

## 七、备份系统说明(为什么重要)

> "没有人能接受养了两个月的电子宠物因为电脑崩溃就死了。"

`backup/github.go` 把**完整存档**(性格/亲密度/年龄/长相/历代墓碑)每天推到用户**自己的私有仓库**。

- **本地优先,GitHub 兜底**:断网照样养,下次启动重试备份
- **跨设备复活**:新电脑首次启动 → 本地无存档 → 自动从 GitHub 拉取 → 宠物原样复活
  (流程已在 `main.go: loadOrCreate` 实现)
- **commit message = 成长日记**:`backup: Day 47 · 亲密度82 · 恶魔阵营 · 健康`,
  提交历史本身就是这只宠物的编年史
- **冲突处理**:多设备养同一只时按 `last_seen` 时间戳取最新(待在 Restore 流程加显式比对)
- **版本回滚**:靠 git 提交历史,误操作能回退到任意一天的状态

---

## 八、快速验证骨架是活的

```bash
go build ./...   # 应无错误
go vet ./...     # 应无警告
go run . --hatch --faction=angel --name=测试 --sprite=ascii --ticks=5
```

应看到:孵化信息(随机性格七轴 + 怪癖)、久别问候、逐 tick 的状态衰减、
ASCII 宠物动画帧、深夜时段的特殊台词、状态告急时的台词。
