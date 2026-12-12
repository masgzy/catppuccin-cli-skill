# Go CLI 终端配色方案通用文档

> 实测版本：github.com/catppuccin/go v0.3.0 / charm.land/lipgloss/v2 v2.1.1（2026-11-28）
> 若版本更新，优先信任官方文档；本文档中标注为"实测"的结论需重新验证。

> 基于 **Catppuccin** 配色（Mocha 深色 + Latte 浅色双口味自适应）
> 使用 **lipgloss** 实现深浅终端自适应，颜色降级由 lipgloss 自动处理
> 适用于任意 Go CLI 项目：将 `ui/styles.go` 复制进项目即可使用，文内示例均可直接运行
> 最后更新：2026-11-28（v2 差异与官方 Go 库 API 已按实测修正）

---

## 1. 设计原则

1. **深浅终端自适应**：用 `lipgloss.AdaptiveColor{Light, Dark}` 定义颜色，根据终端背景自动切换深色/浅色两套取值，无需用户手动配置（v2 中 `AdaptiveColor` 已移至 `charm.land/lipgloss/v2/compat`；`compat.HasDarkBackground` 会向终端发 OSC 11 背景色查询，`NO_COLOR` 存在时会跳过）
2. **中文（CJK）友好**：避免纯黄/纯青作前景色（CJK 笔画密集，高饱和色易糊），配合 ASCII 符号前缀（`OK` `X` `!` `i`）增强色盲可读性
3. **降饱和粉彩**：使用 Catppuccin 的 `#a6e3a1` 而非纯 `#00FF00`，深浅终端下都不刺眼
4. **语义清晰**：9 种语义色（标题/正文/暗淡/成功/警告/错误/路径/数字/信息）+ 1 个关键字色，所有输出通过语义样式而非裸颜色调用

## 2. 配色表（Catppuccin Mocha / Latte）

| 语义 | 变量名 | 深色 (Mocha) | 浅色 (Latte) | 用途 |
|------|--------|------------|------------|------|
| 标题/强调 | `Mauve` | `#cba6f7` | `#8839ef` | 紫色加粗，用于主标题、表头 |
| 正文 | `Text` | `#cdd6f4` | `#4c4f69` | 默认文字（少用，多数用 Dim） |
| 暗淡 | `Subtext` | `#a6adc8` | `#6c6f85` | 次要信息、提示、说明 |
| 成功 | `Green` | `#a6e3a1` | `#40a02b` | "OK"、完成提示 |
| 警告 | `Peach` | `#fab387` | `#fe640b` | "WARN"、部分失败 |
| 错误 | `Red` | `#f38ba8` | `#d20f39` | "FAIL"、错误信息 |
| 路径/URL | `Blue` | `#89b4fa` | `#1e66f5` | 文件路径、链接 |
| 数字/高亮 | `Yellow` | `#f9e2af` | `#df8e1d` | 数字、计数、百分比 |
| 信息 | `Sky` | `#89dceb` | `#04a5e5` | "INFO"、进度条描述 |
| 关键字 | `Pink` | `#f5c2e7` | `#ea76cb` | 选项编号 `[1]`、关键参数名 |

> 说明：Catppuccin 官方共有 **4 种口味**（Latte / Frappé / Macchiato / Mocha），每种口味 26 个颜色。本文档选取 Mocha（深）与 Latte（浅）做双口味自适应，覆盖绝大多数深底/白底终端。如需支持中间色调，参考第 13 节升级与生态，接入官方 Go 库。

## 3. 样式集合（`ui/styles.go`）

每个颜色对应一个 `lipgloss.Style`，命名规则 `XxxStyle`：

| 样式 | 颜色 | 加粗 | 典型用途 |
|------|------|------|---------|
| `TitleStyle` | Mauve | ✓ | 主标题、表头、章节标题 |
| `BodyStyle` | Text | | 正文（少用） |
| `DimStyle` | Subtext | | 次要信息、提示、说明 |
| `SuccessStyle` | Green | ✓ | 成功消息 |
| `WarnStyle` | Peach | ✓ | 警告消息 |
| `ErrorStyle` | Red | ✓ | 错误消息 |
| `PathStyle` | Blue | | 文件路径、URL |
| `NumberStyle` | Yellow | | 数字、计数 |
| `InfoStyle` | Sky | | 信息、进度条 |
| `KeywordStyle` | Pink | ✓ | 选项编号、关键字 |

## 4. 符号前缀（色盲友好）

为避免色盲用户无法区分颜色，所有语义输出同时带符号前缀：

```go
const (
    SymSuccess = "OK"   // 替代 ✓（部分终端不显示）
    SymFail    = "X"    // 替代 ✗
    SymWarn    = "!"    // 替代 ⚠
    SymInfo    = "i"    // 替代 ℹ
    SymArrow   = "->"   // 替代 →
    SymBullet  = "*"    // 替代 •
)
```

> 注：原计划用 Unicode 符号 `✓ ✗ ⚠ ℹ`，但部分 Go 解析器在 `const` 块里对某些 Unicode（如 `ℹ` U+2139）解析异常，改用 ASCII 替代，跨平台兼容性最好。

## 5. 使用方法

### 5.1 输出函数

在 `ui/styles.go` 提供 `Println` 和 `Printf` 两个辅助函数。
注意：`lipgloss.Style` 本身没有 `Println/Printf` 方法，必须通过这两个函数输出：

```go
ui.Println(ui.ErrorStyle, "X 必须指定参数")           // 输出到 stderr
ui.Printf(ui.InfoStyle, "OK 共 %d 个\n", n)           // 格式化输出
ui.Println(ui.TitleStyle, "标题")                     // 自动加 \n
```

### 5.2 多行渲染注意事项

lipgloss 的 `Render()` 会给多行内容加 padding 使其等宽。直接 `Render("line1\nline2")` 会让 `line2` 被填充空格。`Printf` 已内部处理：拆分多行分别渲染再拼接。

```go
// 正确：内部已处理多行
ui.Printf(ui.TitleStyle, "标题: %s\n数值: %d\n", name, n)

// 错误：直接用 style.Render 会出问题
fmt.Println(style.Render("标题: " + name + "\n数值: " + strconv.Itoa(n)))
```

### 5.3 强制启用颜色

默认 lipgloss 会检测 TTY 和 `NO_COLOR` 环境变量。在管道、cron、某些 IDE 终端里颜色会被自动关闭。

**v1 方案**（`termenv`）—— 在 `main.go` 强制启用：

```go
import (
    "github.com/charmbracelet/lipgloss"
    "github.com/muesli/termenv"
)

func main() {
    if os.Getenv("NO_COLOR") == "" {
        lipgloss.SetColorProfile(termenv.TrueColor)
    }
    // ... 其他初始化
}
```

**v2 方案**（`colorprofile`）——所有输出都应经过封装后的 writer；`Style.Render()` 先生成 ANSI 字符串，直接调用 `fmt.Println(style.Render(...))` 会旁路 writer 的颜色降级。示意：

```go
import "github.com/charmbracelet/colorprofile"

func main() {
    w := colorprofile.NewWriter(os.Stdout, os.Environ())
    fmt.Fprintln(w, ui.TitleStyle.Render("标题")) // 写经 colorprofile 包装的流
}
```

只要有任何路径直接写 `os.Stdout`/`os.Stderr`（包括 `fmt.Print*`），该路径就会绕过 writer；需要按流分别封装并统一路由。不要靠 `os.Setenv` / `os.Unsetenv` 临时改写进程全局环境来实现颜色策略：已创建的 writer 使用其创建时传入的环境快照，且环境修改会影响同进程的其他组件。应在创建 writer 前，根据应用策略构造其环境配置，并让所有输出经过相应 writer。

> **v1/v2 都删了？—— v2 已删除 `SetColorProfile`**，改设 `lipgloss.Writer.Profile`。上面那段 v1 代码只适用于 `github.com/charmbracelet/lipgloss`；v2 写法见下节。

#### 环境变量的真实优先级（实测 v1.1.0 / v2.1.1 / termenv v0.16.0 / colorprofile v0.4.3）

| 变量 | termenv（v1） | colorprofile（v2） | 说明 |
|------|----------------|---------------------|------|
| `NO_COLOR` | `!= ""` 即禁色（存在且非空） | `strconv.ParseBool` 判定，**`NO_COLOR=0` 不会禁色** | v1 合规；v2 偏离 no-color.org 规范 |
| `CLICOLOR=0` | 禁色 | 禁色 | 两者一致 |
| `CLICOLOR_FORCE=1` | 覆盖 `NO_COLOR`？**否**——`EnvColorProfile()` 先判 `EnvNoColor()` 就返回 | 同样先判 `envNoColor()` 并 return | **`NO_COLOR` 压过 `CLICOLOR_FORCE`**（v1/v2 均是） |
| `CLICOLOR_FORCE=1` + `TERM=dumb` | **会重新上色**（`p == Ascii` 时被提升为 ANSI） | **会重新上色**（`NoTTY` 被提升为 ANSI） | **两个版本都让 `CLICOLOR_FORCE` 压过 `TERM=dumb`** |
| `TERM=dumb` | → `Ascii`（无色） | → `NoTTY`（无色） | 单独存在时两者都禁色 |

策略顺序应由应用在输出路径统一执行。v1/v2 库对各环境变量的解析细节会随版本变化；核对所选版本的实现，并确保 writer 在策略确定后创建。不要用 `os.Setenv` / `os.Unsetenv` 在 `init()` 里模拟优先级：这是进程级全局副作用，也可能无法修复已经生成的字符串或绕过 writer 的输出。

```go
// 按项目策略决定环境与输出通道；不要在库初始化期间改写全局环境。
// v2 的格式化输出和 Render 结果均应写入对应的包装 writer。
w := colorprofile.NewWriter(os.Stdout, os.Environ())
fmt.Fprintln(w, ui.TitleStyle.Render("标题"))
```

> 完整优先级链见 SKILL.md 硬约束 3；需要精确兼容该链时，应在应用层实现显式开关裁决并据此配置每个 writer。

## 6. 边框样式（圆角）

用 `lipgloss.RoundedBorder()` 画圆角框，四角对齐：

```go
var BoxStyle = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(Mauve).
    Padding(0, 2)

// 带标题的框（标题叠在顶边框中间）
content := "line1\nline2"
box := BoxWithTitle("标题", content)
fmt.Println(box)
```

输出：

```
╭────────── 标题 ──────────╮
│                          │
│ line1                    │
│ line2                    │
│                          │
╰──────────────────────────╯
```

### 关键实现细节

1. **按 rune 切割，不是 byte**：圆角字符 `╭` 是 3 字节 UTF-8，`top[:1]` 会切坏。必须用 `[]rune(top)[0]`
2. **lipgloss 自动处理 CJK 宽度**：中文字符占 2 格，`lipgloss.Width("中文")` 返回 4，不能用 `len()`

```go
// BoxWithTitle 的关键代码（按 rune 切）
runes := []rune(top)
leftCorner := string(runes[0])
rightCorner := string(runes[len(runes)-1])
newTop := leftCorner + strings.Repeat("─", leftPad-1) + styledTitle +
          strings.Repeat("─", rightPad-1) + rightCorner
```

## 7. 表格样式（圆角）

用 `go-pretty/v6/table` 的 `StyleRounded`：

```go
import (
    "github.com/jedib0t/go-pretty/v6/table"
    "github.com/jedib0t/go-pretty/v6/text"
)

func PrintTable(headers []string, rows [][]string) {
    t := table.NewWriter()
    t.SetOutputMirror(os.Stdout)

    // 圆角样式，关闭表头大写转换
    style := table.StyleRounded
    style.Format.Header = text.FormatDefault
    t.SetStyle(style)

    // 表头紫色加粗
    headerRow := make(table.Row, len(headers))
    for i, h := range headers {
        headerRow[i] = lipgloss.NewStyle().Bold(true).Foreground(Mauve).Render(h)
    }
    t.AppendHeader(headerRow)

    // 数据行：数字列黄色，其他默认
    for _, row := range rows {
        r := make(table.Row, len(row))
        for i, cell := range row {
            if isNumber(cell) {
                r[i] = lipgloss.NewStyle().Foreground(Yellow).Render(cell)
            } else {
                r[i] = cell
            }
        }
        t.AppendRow(r)
    }

    t.Render()
}
```

输出示例（数据为演示用的中性内容）：

```
╭────────────┬────────────┬─────────────────────────┬────────╮
│ 名称       │ 标识       │ 链接                    │ 数量   │
├────────────┼────────────┼─────────────────────────┼────────┤
│ 示例条目甲 │ example-a  │ https://example.com/a   │ 273    │
│ 示例条目乙 │ example-b  │ https://example.com/b   │ 118    │
╰────────────┴────────────┴─────────────────────────┴────────╯
```

### 边框降级策略（健壮性）

圆角字形 `╭╮╰╯` 在老终端与部分 Windows 光栅字体下可能缺失或错位。与颜色降级同理：仅在输出环境确认良好时使用圆角，否则回退到方角 `StyleLight`（`─│┌┐└┘` 所有终端必备）。使用时将 `PrintTable` 中的 `style := table.StyleRounded` 替换为 `style := pickTableStyle()` 即可：

```go
import "github.com/mattn/go-isatty"

func pickTableStyle() table.Style {
    switch {
    case !isatty.IsTerminal(os.Stdout.Fd()) && !isatty.IsCygwinTerminal(os.Stdout.Fd()):
        return table.StyleLight // 管道/重定向：纯文本环境
    case os.Getenv("NO_COLOR") != "", os.Getenv("TERM") == "dumb":
        return table.StyleLight // 降级环境：字形兜底
    default:
        return table.StyleRounded // 现代交互终端：圆角
    }
}
```

## 8. 进度条样式

基于 lipgloss 自实现，无额外依赖：

```go
// 填充部分绿色，空白部分暗淡
bar := lipgloss.NewStyle().Foreground(Green).Render(strings.Repeat("█", filled)) +
       DimStyle.Render(strings.Repeat("░", width-filled))

// 数字用黄色
fmt.Fprintf(os.Stderr, "\r%s %s %s/%s %s %.1fit/s",
    InfoStyle.Render(desc), bar,
    NumberStyle.Render(fmt.Sprintf("%d", current)),
    NumberStyle.Render(fmt.Sprintf("%d", total)),
    KeywordStyle.Render(fmt.Sprintf("%5.1f%%", pct*100)),
    rate)
```

> **非 TTY 场景注意**：`\r` 回绘在管道、CI 日志里会留下大量碎片行。检测到 stderr 非 TTY 时应改为：每 N 条记录打印一行以 `\n` 结尾的进度，或仅在开始/结束各输出一行。判定方式见第 11 节健壮性清单第 3 条。

## 9. 效果示意（深色终端 Mocha 配色）

以下为通用示例程序的典型输出（`[x]` 标注实际渲染颜色）：

```
正常输出（深色终端 Mocha 配色）：
  [紫色加粗] myapp 数据同步  workers=8  模式=goroutine
  [暗淡] 获取数据: https://example.com/
  [绿色加粗] 标签 (tags)
  ╭────────┬────────┬────────╮
  │ [紫色] slug │ [紫色] 名称 │ [紫色] 数量 │  ← 表头紫色加粗
  ├────────┼────────┼────────┤
  │ docs   │ 文档   │ [黄色] 273 │              ← 数字黄色
  ╰────────┴────────┴────────╯
  [暗淡] 共 6 个标签，22 个分类
```

## 10. 中文输出注意事项

1. **避免 `Yellow` 当前景正文**：`#f9e2af` 在白底终端几乎不可见，CJK 笔画更密更糊。黄色仅用于数字、计数等少量高亮
2. **避免 `Cyan`+`Yellow` 组合**：红绿色盲群体（约占男性 8%）难区分，且亮度接近
3. **正文不要用纯色**：`#FF0000`/`#00FF00` 刺眼且浅色终端灼眼。Catppuccin 的降饱和粉彩对 CJK 更友好
4. **Bold 对中文提升明显**：CJK 笔画细，`Bold(true)` 能显著增强小字号下可读性
5. **对齐用 `lipgloss.Width()`**：中文字符宽度为 2，`len("中文")=6` 但显示宽 4，直接拼接会错位
6. **边框字形兜底**：`╭╮╰╯` 属于 Unicode Box Drawing 区块，现代等宽字体基本都有，但 Windows conhost 光栅字体、部分精简终端会缺字形。生产环境按第 7 节降级策略回退 `StyleLight`，不要为个别平台单独造符号

## 11. 健壮性清单（Robustness Checklist）

配色方案"在作者自己的终端好看"很容易，"在 CI、cron、老终端、Windows 上都正确"才是工程化的分水岭。以下清单按"必做 → 建议做"排序，新项目上线前建议逐项自查；每一条都在真实项目中翻过车。

1. **颜色降级链路（必做）**：TrueColor → 256 色 → 16 色 → 单色的降级由 lipgloss 自动完成（v1 经 termenv，v2 经 colorprofile），但"自动"不等于"正确"。需在 `TERM=xterm`、`TERM=xterm-256color`、`TERM=dumb` 下实测，确认成功/失败/警告在纯单色下仍可分辨——这正是第 4 节符号前缀的设计意图：颜色只是增强，语义绝不依赖颜色。
2. **环境变量约定（必做）**：遵守社区约定而不是自创 `--color` 开关：`NO_COLOR`（存在且非空即禁用）、`CLICOLOR=0`（显式关闭）、`CLICOLOR_FORCE=1`（强制开启，CI 中定位问题时有用）、`TERM=dumb`（视作无能力终端）。`NO_COLOR` 压过 `CLICOLOR_FORCE`（v1/v2 的 termenv/colorprofile 都保证这一点）；但**两者都让 `CLICOLOR_FORCE` 压过 `TERM=dumb`**，需自己加守卫（见第 5.3 节）。第 5.3 节的强制启用逻辑必须保留 `NO_COLOR` 判断，否则会覆盖用户意愿。
3. **非 TTY 输出（必做）**：管道、重定向、cron、CI 中默认关闭颜色与圆角边框。判定用 `go-isatty`（`isatty.IsTerminal` + `IsCygwinTerminal` 覆盖 Git Bash/MSYS）。写日志文件的输出永远纯文本，不留任何转义序列。**v2 特别注意**：降级发生在写出端，必须经 `lipgloss.Writer` / `lipgloss.Fprint` / `colorprofile.NewWriter` 写出，`fmt.Println(style.Render(...))` 会漏出转义序列。
4. **SIGPIPE / EPIPE（建议）**：`myapp | head -n 1` 场景下游提前退出。Go 运行时对 stdout/stderr 的 EPIPE 默认以 SIGPIPE 结束进程，与 Unix 工具行为一致、通常无需处理；但自定义 writer（日志文件、socket）必须检查写入错误，避免连接断开后错误刷屏。
5. **终端宽度与窄终端（建议）**：优先读 `COLUMNS`，其次 ioctl（`golang.org/x/term` 的 `term.GetSize`）。宽度不足时用 `lipgloss.MaxWidth` 或自定义截断（追加 `…`），不要让边框折行错位；CJK 内容宽度一律 `lipgloss.Width()` 计算（第 10 节第 5 条）。
6. **并发输出安全（建议）**：多 goroutine 直接写 stderr 会交错成乱码。约定：进度条仅由单一 goroutine 重绘；普通输出经带互斥锁的 `ui.Printf`。样式对象是只读的、可并发，风险只在写入端。
7. **Windows 兼容（建议）**：conhost 的 VT 处理由 termenv/colorprofile 自动启用，Windows Terminal 无兼容问题；真正的坑是老光栅字体缺 Box Drawing 字形，统一走第 7 节降级即可，不要为 Windows 单独维护一套符号表。
8. **发版测试矩阵（建议）**：至少覆盖 `TERM=dumb`、`NO_COLOR=1`、`CLICOLOR_FORCE=1`、输出重定向到文件、`| head`、tmux（常被压到 256 色）、Windows Terminal、SSH 会话八种环境；每项检查无乱码、无残留转义序列、退出码正确。

## 12. 依赖清单

| 库 | 版本 | 用途 |
|----|------|------|
| `github.com/charmbracelet/lipgloss` | v1.1.0（v1 末版） | 样式、边框、自适应颜色（v1 路线） |
| `charm.land/lipgloss/v2` | v2.1.1 | 同上（v2 路线；`Render()` 不感知终端，须经 Writer 写出） |
| `charm.land/lipgloss/v2/compat` | 同上 | v2 的 `AdaptiveColor` 所在子包 |
| `github.com/muesli/termenv` | v0.16.0 | 终端检测、强制 TrueColor（仅 v1） |
| `github.com/charmbracelet/colorprofile` | v0.4.3 | 终端色彩 profile 检测与降级（v2 推荐） |
| `github.com/catppuccin/go` | v0.3.0（官方） | 官方调色板，作为色值单一来源（可选） |
| `github.com/jedib0t/go-pretty/v6` | v6.8.3 | 表格渲染（圆角 + CJK 宽度） |
| `github.com/mattn/go-isatty` | v0.0.20 | TTY 检测（termenv 间接依赖，健壮性清单直接使用） |
| `golang.org/x/term` | v0.x | 终端尺寸检测（可选，用于窄终端适配） |
| `github.com/mattn/go-runewidth` | v0.0.16（v1）/ v0.0.24（v2） | （间接）East Asian Width 计算 |
| `github.com/fatih/color` | v1.17.0 | （遗留）config 包日志函数，可逐步移除 |

## 13. 升级与生态：lipgloss v2 与 Catppuccin 官方 Go 库

### 13.1 lipgloss v1 → v2 迁移要点（2026-11-28 核实）

| 项目 | v1 | v2 |
|------|----|----|
| 模块路径 | `github.com/charmbracelet/lipgloss` | `charm.land/lipgloss/v2` |
| 颜色 profile 检测 | `termenv`（`SetColorProfile`） | 内置 `colorprofile`（自动降级 + CSI 处理） |
| 非 TTY 输出 | 样式自带 renderer，自动输出纯文本 | **只有经 `lipgloss.Writer` / `lipgloss.Fprint` / `colorprofile.NewWriter` 写出时才剥 ANSI**；直接 `fmt.Println(style.Render(...))` 会残留转义序列 |
| `Renderer` / `SetColorProfile` | 有 | **已删除**（改设 `lipgloss.Writer.Profile`） |
| `lipgloss.AdaptiveColor` | 在主包 | **已移到 `charm.land/lipgloss/v2/compat`** |
| 渲染性能 | 基线 | 高度优化的渲染与图层合成 |

迁移步骤：替换 import 路径 → 移除 `termenv` 依赖改用 `colorprofile.Writer` → 按官方升级指南核对 API 变更（见参考链接 `UPGRADE_GUIDE_V2.md`）。

> **v2 落地要点（实测 v2.1.1）**：`Style.Render()` 本身**不感知终端**，无条件按 truecolor 生成 ANSI；颜色降级完全由写出端的 `colorprofile.Writer` 负责。因此 v2 下必须经 `lipgloss.Println(...)` / `lipgloss.Fprintln(os.Stderr, ...)` 或自建 `colorprofile.NewWriter(os.Stdout, os.Environ())` 输出，否则管道与 CI 日志里会残留转义序列。

### 13.2 Catppuccin 官方 Go 库（可选：替代手写色值）

如果希望色值随官方调色板自动更新、并支持全部 4 种口味，可引入官方库 `github.com/catppuccin/go`（由 Whiskers 生成；`Flavor` 是接口，`Color` 是**结构体**，含 `Hex` / `RGB` / `HSL` 三个**字段**）：

```go
// 包名默认是 catppuccingo，务必显式别名成 catppuccin（官方 README 亦如此要求）
import catppuccin "github.com/catppuccin/go"

mocha := catppuccin.Mocha
latte := catppuccin.Latte

// 取色用方法调用：Mauve() 返回 Color 结构体
// 注意 .Hex 是字段不是方法，不能写 .Hex()
fmt.Println(mocha.Mauve().Hex)   // "#cba6f7"
fmt.Println(mocha.Mauve().RGB)   // [203 166 247]
fmt.Println(mocha.Mauve().HSL)   // [267 0.84 0.81]

// 传给 lipgloss
style := lipgloss.NewStyle().Foreground(lipgloss.Color(catppuccin.Mocha.Mauve().Hex))

// 按名字取口味（大小写不敏感，未匹配返回 nil）
if f := catppuccin.Variant("mocha"); f != nil {
    fmt.Println(f.Name())
}
```

> 提示：官方库适合作为**色值单一来源**；样式定义、自适应切换仍建议保留本文档的 `AdaptiveColor` 方案，两者可叠加使用。v2 项目里 `AdaptiveColor` 要从 `charm.land/lipgloss/v2/compat` 引入。

## 14. 扩展：添加新语义色

如需添加新颜色（如"路径"和"URL"分开），按以下步骤：

1. 在 `ui/styles.go` 的颜色变量区添加：

   ```go
   var (
       // ...
       // v2：AdaptiveColor 已移出主包，需从 compat 子包引入
       Lavender = compat.AdaptiveColor{Light: "#7287fd", Dark: "#b4befe"}
   )
   ```

   > v1 项目仍写 `lipgloss.AdaptiveColor{...}`。若不想引入 `compat`，可退回本文档原有的手写 hex 常量写法（v1/v2 通用）。

2. 在样式集合区添加：

   ```go
   var (
       // ...
       LinkStyle = lipgloss.NewStyle().Foreground(Lavender).Underline(true)
   )
   ```

3. 使用：

   ```go
   ui.Println(ui.LinkStyle, "https://example.com")
   ```

## 15. 参考链接

**官方资源**

- Catppuccin 官方配色：https://catppuccin.com/palette/
- Catppuccin GitHub 仓库：https://github.com/catppuccin/catppuccin
- Catppuccin Go 库：https://pkg.go.dev/github.com/catppuccin/go
- lipgloss 文档：https://github.com/charmbracelet/lipgloss
- lipgloss v2 升级指南：https://github.com/charmbracelet/lipgloss/blob/main/UPGRADE_GUIDE_V2.md
- colorprofile 包：https://pkg.go.dev/github.com/charmbracelet/colorprofile
- go-pretty 表格：https://github.com/jedib0t/go-pretty
- East Asian Width（UAX #11）：https://www.unicode.org/reports/tr11/
- NO_COLOR 约定：https://no-color.org/
- CLICOLOR/CLICOLOR_FORCE 约定：https://bixense.com/clicolors/
- golang.org/x/term：https://pkg.go.dev/golang.org/x/term
- go-isatty：https://github.com/mattn/go-isatty

**社区资源**

- HelloGitHub 收录页：https://hellogithub.com/repository/catppuccin/catppuccin
- 终端主题收录站：https://terminals.voidpion.app/themes/catppuccin/

---
*AI生成*
