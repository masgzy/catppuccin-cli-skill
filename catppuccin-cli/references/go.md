# Go CLI 终端配色方案通用文档

> 核实版本：github.com/catppuccin/go v0.3.0 / charm.land/lipgloss/v2 v2.1.1 / github.com/charmbracelet/lipgloss v1.1.0 / termenv v0.16.0 / colorprofile v0.4.3
> Agent 报告记录了上述版本的隔离测试；本轮复审核对关键源码/API，但未独立复跑完整 Go 依赖矩阵，具体限制见根目录修订说明。

> 基于 **Catppuccin** 配色（Mocha 深色 + Latte 浅色双口味自适应）
> 使用 **lipgloss** 实现深浅终端自适应，颜色降级由 lipgloss 自动处理
> 示例覆盖 Go CLI 的常见配色路径；各代码段是 API 参考，按 v1/v2 选择并整合所需依赖、初始化和应用逻辑后使用。
> 最后更新：2026-12-12。lipgloss v2.1.1 的 go.mod 要求 Go 1.26+，colorprofile v0.4.3 要求 Go 1.25+；选定版本后先检查工具链要求。

---

## 1. 设计原则

1. **深浅终端自适应**：用 `lipgloss.AdaptiveColor{Light, Dark}` 定义颜色，根据终端背景自动切换深色/浅色两套取值，无需用户手动配置（v2 中 `AdaptiveColor` 已移至 `charm.land/lipgloss/v2/compat`；`compat.HasDarkBackground` 会向终端发 OSC 11 背景色查询，`NO_COLOR` 非空时跳过）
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

> 注：不用 Unicode 符号 `✓ ✗ ⚠ ℹ` 与 Go 语法无关（Go 完全支持 Unicode 字面量），原因与其它语言文档一致：部分终端/字体缺字形、部分 CI 日志采集器会转成乱码。ASCII 替代跨平台兼容性最好。

## 5. 使用方法

### 5.1 输出函数（v1 与 v2 的写出路径不同）

`lipgloss.Style` 本身没有打印方法，渲染完的字符串要写到对应的流。两个主版本的关键差异：

- **v1**（`github.com/charmbracelet/lipgloss`）：默认 renderer 的 `Render()` 按 stdout profile 降级，但它采用 termenv 原生环境语义，不自动兑现本文件的完整优先级。按本项目策略时，为 stdout/stderr 分别创建 renderer，先用 `resolveColorMode()` 决定 profile，再用对应 renderer 的 `NewStyle()` 构造样式。每个字符串只能写到与其 renderer 对应的流。
- **v2**（`charm.land/lipgloss/v2`）：`Style.Render()` 不感知终端、无条件生成 ANSI；写出端必须经 5.1 配好的 `colorprofile` writer，否则管道里残留转义序列。

```go
import (
    "os"
    "strings"
)

type ColorMode uint8

const (
    ColorAuto ColorMode = iota
    ColorOff
    ColorOn
)

func resolveColorMode(colorArg string) ColorMode {
    if v, ok := os.LookupEnv("NO_COLOR"); ok && v != "" { return ColorOff }
    if strings.EqualFold(os.Getenv("TERM"), "dumb") { return ColorOff }
    if os.Getenv("CLICOLOR") == "0" { return ColorOff }
    switch colorArg {
    case "never": return ColorOff
    case "always": return ColorOn
    case "", "auto":
    default: panic("colorArg must be validated as auto|never|always")
    }
    for _, key := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
        if v, ok := os.LookupEnv(key); ok && v != "" && v != "0" { return ColorOn }
    }
    return ColorAuto
}
```

**v2 输出层**（仅 `charm.land/lipgloss/v2` 项目需要此段依赖）：

```go
import (
    "fmt"
    "io"
    "os"

    "charm.land/lipgloss/v2"
    "github.com/charmbracelet/colorprofile"
)

func newV2Writer(file *os.File, mode ColorMode) *colorprofile.Writer {
    w := colorprofile.NewWriter(file, os.Environ())
    switch mode {
    case ColorOff:
        w.Profile = colorprofile.NoTTY // 全剥 ANSI 属性，满足零 ANSI
    case ColorOn:
        w.Profile = colorprofile.TrueColor
    // Auto 保留 writer 按此 file 的 TTY/终端能力探测结果。
    }
    return w
}

var StdoutW, StderrW io.Writer

func InitColorOutput(colorArg string) {
    mode := resolveColorMode(colorArg) // colorArg 由 CLI 解析器校验
    StdoutW = newV2Writer(os.Stdout, mode)
    StderrW = newV2Writer(os.Stderr, mode)
}

func Println(style lipgloss.Style, msg string) {
    fmt.Fprintln(StdoutW, style.Render(msg))
}

func PrintfErr(style lipgloss.Style, format string, a ...any) {
    rendered := style.Render(fmt.Sprintf(format, a...))
    fmt.Fprint(StderrW, rendered) // 已渲染文本用 Fprint，不能再当格式串解析
}
```

- **v1**（`github.com/charmbracelet/lipgloss`）：`Render()` 在 renderer 内降级；每个目标流创建自己的 renderer，并用 `Renderer.NewStyle()` 构造绑定该 renderer 的样式。`ColorOff` 时把 renderer profile 设为 `termenv.Ascii`，`ColorOn` 设为 `termenv.TrueColor`，`ColorAuto` 保留检测结果。不要拿 stdout renderer 生成的字符串写 stderr。
- **v2**（`charm.land/lipgloss/v2`）：`Style.Render()` 不感知终端、无条件生成 ANSI；所有输出必须经上面配置过的目标流 writer。不能直接用 `fmt.Print*` 写已渲染字符串到进程标准流。

`resolveColorMode` 是优先级的应用层裁决；v2 的 `colorprofile.NewWriter` 默认环境解析不等价于它。Off 明确设为 `NoTTY`，因为 v2 的 `ASCII` profile 仍会保留 bold 等文本属性。

### 5.2 多行渲染注意事项

lipgloss 的 `Render()` 会给多行内容加 padding 使其等宽。直接 `Render("line1\nline2")` 会让 `line2` 被填充空格。项目封装的输出辅助函数应内部处理：拆分多行分别渲染再拼接。

```go
func printLines(out io.Writer, style lipgloss.Style, name string, n int) {
    lines := strings.Split(fmt.Sprintf("标题: %s\n数值: %d", name, n), "\n")
    parts := make([]string, len(lines))
    for i, line := range lines {
        parts[i] = style.Render(line)
    }
    fmt.Fprintln(out, strings.Join(parts, "\n"))
}

// v2: out 传入经过策略配置的 ui.StdoutW；v1: 使用 stdout renderer 绑定的 style 和 os.Stdout。
printLines(ui.StdoutW, ui.TitleStyle, name, n)
```

```go
func incorrectMultiLineRender(name string, n int) {
    // 错误：语法有效，但一次 Render 多行字符串会让第二行补空格
    fmt.Println(ui.TitleStyle.Render(fmt.Sprintf("标题: %s\n数值: %d", name, n)))
}
```

### 5.3 按统一优先级配置 renderer / writer

不要只在 `--color=always` 分支设置 TrueColor；所有模式先调用 5.1 的 `resolveColorMode()`，再为每个实际输出流创建独立渲染器或 writer。

**v1**（`github.com/charmbracelet/lipgloss`）：

```go
import (
    "fmt"
    "os"

    "github.com/charmbracelet/lipgloss"
    "github.com/muesli/termenv"
)

// ColorMode / resolveColorMode 定义见 5.1；renderer 按实际文件分别创建。
func newV1Renderer(file *os.File, mode ColorMode) *lipgloss.Renderer {
    r := lipgloss.NewRenderer(file)
    switch mode {
    case ColorOff:
        r.SetColorProfile(termenv.Ascii)
    case ColorOn:
        r.SetColorProfile(termenv.TrueColor)
    // Auto 让 renderer 按实际 file 和 termenv 环境探测。
    }
    return r
}

func main() {
    colorArg := "auto" // 用你的 CLI parser 解析并校验 auto|never|always
    mode := resolveColorMode(colorArg)
    outR, errR := newV1Renderer(os.Stdout, mode), newV1Renderer(os.Stderr, mode)
    outStyle := outR.NewStyle().Foreground(lipgloss.Color(Mauve))
    errStyle := errR.NewStyle().Foreground(lipgloss.Color(Red))
    fmt.Fprintln(os.Stdout, outStyle.Render("标题"))
    fmt.Fprintln(os.Stderr, errStyle.Render("X 操作失败"))
}
```

> termenv 0.16.0 `EnvColorProfile()` 的默认优先级不是此处应用契约：它允许 `CLICOLOR_FORCE` 反超 `CLICOLOR=0`，虽然 `NO_COLOR` 会先拦截强制；`CLICOLOR_FORCE` 也能反超 `TERM=dumb`。因此应用先裁决模式，再设置绑定各自 file 的 renderer profile；不要仅调用包级 `lipgloss.SetColorProfile` 后假设 stdout / stderr 和全部禁色规则都已处理。

**v2**（`charm.land/lipgloss/v2`）：直接复用 5.1 的 `InitColorOutput(colorArg)` 与逐流 writer；`ColorOff` 设 `colorprofile.NoTTY`（移除所有 ANSI 属性），`ColorOn` 设 `TrueColor`，`Auto` 按目标 file 探测。


#### 环境变量的真实优先级（termenv v0.16.0 / colorprofile v0.4.3，2026-12-12 源码与隔离测试核实）

| 变量 | termenv（v1 路线） | colorprofile（v2 路线） | 与统一优先级链的差异 |
|------|-------------------|------------------------|---------------------|
| `NO_COLOR` | 非空即禁色（`!= ""`，`NO_COLOR=0` 也禁色） | `strconv.ParseBool` 判定：仅 `1`/`t`/`T`/`true` 等真值禁色；`0`、`false`、空值与非法值**都不禁色** | 两库语义不同；v2 与"非空即禁色"冲突 |
| `CLICOLOR=0` | 禁色，但 `CLICOLOR_FORCE` 非 `"0"` 时被反超（`EnvNoColor` 的实现） | **无效**（不会禁色；只有 `CLICOLOR=1` 在 TTY 上提升 profile） | v1 可被强制变量反超；v2 完全忽略 |
| `NO_COLOR` vs `CLICOLOR_FORCE=1` | `EnvColorProfile()` 先判 `EnvNoColor()` 即返回 → `NO_COLOR` 压过强制 | TTY 下 `NO_COLOR` 封顶 ASCII（压过强制）；**非 TTY 下 `CLICOLOR_FORCE` 把 `NoTTY` 提升为 ANSI，反超 `NO_COLOR`** | v2 非 TTY 场景与"禁色压过强制"冲突 |
| `CLICOLOR_FORCE=1` + `TERM=dumb` | **重新上色**（`p == Ascii` 被提升为 ANSI） | **重新上色**（`NoTTY` 被提升为 ANSI） | 两库都让强制压过 dumb → 应用层必须加 dumb 守卫 |
| `TERM=dumb` | → `Ascii`（无色） | → `NoTTY`（无色；写出端连 bold 一起剥） | 与约定一致 |
| `FORCE_COLOR` | 不读取 | 不读取 | 属应用层约定，两库都不处理 |

写出端与"零 ANSI"目标相关的差异：colorprofile 的 `Writer` 在 `NoTTY` profile 下全剥（bold 也剥掉，零 ANSI）；`ASCII` profile（`NO_COLOR` 真值 + TTY）只剥颜色、**保留 bold 等属性**。v2 下要满足"禁色即纯文本"，可让应用层把 `Writer.Profile` 直接设为 `NoTTY`，或禁色时改用不带属性的样式渲染。

策略顺序应由应用在输出路径统一执行。v1/v2 库对各环境变量的解析细节会随版本变化；核对所选版本的实现，并确保 writer 在策略确定后创建。不要用 `os.Setenv` / `os.Unsetenv` 在 `init()` 里模拟优先级：这是进程级全局副作用，也可能无法修复已经生成的字符串或绕过 writer 的输出。

```go
// 应用启动时只解析一次；随后所有输出都必须经过按该模式配置的流 writer。
InitColorOutput(colorArg)
fmt.Fprintln(StdoutW, ui.TitleStyle.Render("标题"))
fmt.Fprint(StderrW, ui.ErrorStyle.Render("X 操作失败"))
```



> 完整优先级链见 SKILL.md 硬约束 3；需要精确兼容该链时，应在应用层实现显式开关裁决并据此配置每个 writer。

## 6. 边框样式（圆角）

用 `lipgloss.RoundedBorder()` 画圆角框，四角对齐：

```go
// 创建 BoxStyle 前已初始化颜色模式。v1 样式绑定对应 stream 的 renderer；v2 使用样式后经目标 writer 写出。
var BoxStyle = lipgloss.NewStyle().
    Border(lipgloss.RoundedBorder()).
    BorderForeground(Mauve).
    Padding(0, 2)

content := "line1\nline2"
box := BoxWithTitle("标题", content)
// 本调用为 v2 stdout 示例；v1 使用 stdout renderer 对应样式后 fmt.Println(box)。
fmt.Fprintln(ui.StdoutW, box)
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

// v2/stdout 示例；先调用 InitColorOutput。v1 应从绑定 stdout 的 renderer.NewStyle() 创建单元格样式。
func PrintTable(out io.Writer, headers []string, rows [][]string) {
    t := table.NewWriter()
    // out = os.Stdout（v1）或经过颜色策略配置的 writer（v2）。
    t.SetOutputMirror(out)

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
// 本段展示 v2：lipgloss v2 的 Style 不绑定 renderer，stderr writer 在写出时执行 profile 降级。
bar := lipgloss.NewStyle().Foreground(Green).Render(strings.Repeat("█", filled)) +
    DimStyle.Render(strings.Repeat("░", width-filled))
progress := fmt.Sprintf("%s %s %s/%s %s %.1fit/s",
    InfoStyle.Render(desc), bar,
    NumberStyle.Render(fmt.Sprintf("%d", current)),
    NumberStyle.Render(fmt.Sprintf("%d", total)),
    KeywordStyle.Render(fmt.Sprintf("%5.1f%%", pct*100)), rate)
stderrTTY := isatty.IsTerminal(os.Stderr.Fd()) || isatty.IsCygwinTerminal(os.Stderr.Fd())
if stderrTTY {
    fmt.Fprintf(ui.StderrW, "\r%s", progress)
} else if shouldReportProgress {
    fmt.Fprintln(ui.StderrW, progress)
}

// v1 请用 errR.NewStyle() 生成上述语义样式，再输出到 os.Stderr；
// 不要用包级 lipgloss.NewStyle()（绑定默认 stdout renderer）写 stderr。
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
2. **环境变量约定（必做）**：统一优先级链：`NO_COLOR`（非空即禁色）> `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `CLICOLOR_FORCE=1` / `FORCE_COLOR=1` > 按流探测 TTY。库的原生行为与该链不完全一致（第 5.3 节表格）：termenv 让 `CLICOLOR_FORCE` 反超 `CLICOLOR=0`；colorprofile 不认 `CLICOLOR=0`、对 `NO_COLOR` 采用 ParseBool 语义（`0`/`false`/空值都不禁色）、且非 TTY 下 `CLICOLOR_FORCE` 会反超 `NO_COLOR`；**两个库都让 `CLICOLOR_FORCE` 压过 `TERM=dumb`**，`FORCE_COLOR` 两库都不读取。因此应用层必须自己裁决整条链，强制开启逻辑必须保留禁色守卫（见第 5.3 节）。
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

> Agent 报告在 v1.1.0 / v2.1.1 默认解析的特定依赖组合下遇到 `x/cellbuf` 与 `x/ansi` API 编译冲突。这不代表 Go 模块机制禁止两个主版本共存，也不代表所有传递依赖版本组合都失败。本 Skill 建议按项目路线选择一个主版本；迁移期若必须并用，应检查实际 go.mod/go.sum 并验证依赖组合。

## 13. 升级与生态：lipgloss v2 与 Catppuccin 官方 Go 库

### 13.1 lipgloss v1 → v2 迁移要点（2026-11-28 核实）

| 项目 | v1 | v2 |
|------|----|----|
| 模块路径 | `github.com/charmbracelet/lipgloss` | `charm.land/lipgloss/v2` |
| 颜色 profile 检测 | `termenv`（`SetColorProfile`） | 内置 `colorprofile`（自动降级 + CSI 处理） |
| 非 TTY 输出 | 默认 renderer 自带降级；本 Skill 的完整优先级仍应先用 `resolveColorMode()` 配置每流 renderer | **只有经 writer 写出时才降级 ANSI**；lipgloss 的便捷 `Fprintln` 会创建默认 colorprofile writer，其原生环境优先级不等于本 Skill 契约；精确兼容时用 5.1 的 `InitColorOutput` |
| `Renderer` / `SetColorProfile` | 有 | **已删除**（改设 `lipgloss.Writer.Profile`） |
| `lipgloss.AdaptiveColor` | 在主包 | **已移到 `charm.land/lipgloss/v2/compat`** |
| 渲染性能 | 基线 | 高度优化的渲染与图层合成 |

迁移步骤：替换 import 路径 → 移除 `termenv` 依赖改用 `colorprofile.Writer` → 按官方升级指南核对 API 变更（见参考链接 `UPGRADE_GUIDE_V2.md`）。

> **v2 落地要点（实测 v2.1.1）**：`Style.Render()` 本身不感知终端、会生成 ANSI；未经包装直接 `fmt.Println(style.Render(...))` 会把 ANSI 留在管道。`lipgloss.Println` / `Fprintln` 虽会包装 writer，但使用库自身的环境裁决；需要遵守本文完整优先级时，应先调用 5.1 的 `InitColorOutput()`，并将所有 stdout/stderr 输出路由到对应 writer。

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
   ui.Println(ui.LinkStyle, "https://example.com") // v2 经封装 writer；v1 用 fmt.Println(ui.LinkStyle.Render(...))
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
