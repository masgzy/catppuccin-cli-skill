# Rust CLI 终端配色方案通用文档

> 参考版本：`catppuccin` 2.9.1、`owo-colors` 4.4.0；相关 API 按版本文档/源码核对。项目需按目标 Rust 版本验证依赖 MSRV。

> 使用 **owo-colors** 应用 Catppuccin 样式；终端是否着色由本文 `init_color_policy()` + `paint()` 按统一优先级和实际输出流裁决。`owo-colors` 不负责颜色深度自动降级。
> 本文展示可复用的函数和局部示例；将其整合进项目时需按自己的 CLI 参数、输出架构和依赖 feature 调整。

---

## 1. 设计原则

1. **深浅双口味显式切换**：Rust 生态没有现成的"终端背景色探测"。可靠做法是查终端背景色的 OSC 11 查询，但那是向终端写转义序列——本方案不采用（见第 5.4 节）。改用 `CLI_THEME=mocha|latte` 环境变量或 `--theme` 参数显式切换，默认 Mocha。
2. **中文（CJK）友好**：避免纯黄/纯青作前景色（CJK 笔画密集，高饱和色易糊），配合 ASCII 符号前缀（`OK` `X` `!` `i`）增强色盲可读性。
3. **降饱和粉彩**：使用 Catppuccin 的 `#a6e3a1` 而非纯 `#00FF00`，深浅终端下都不刺眼。
4. **语义清晰**：10 种语义色（标题/正文/暗淡/成功/警告/错误/路径/数字/信息/链接）+ 1 个关键字色，所有输出通过语义样式而非裸颜色调用。
5. **色值单一来源**：色值全部来自官方 `catppuccin` crate，业务代码里禁止硬编码 hex。

> 不要假设第三方库的环境策略等同于本 Skill 的规则：
> - `owo-colors` 的 `.style(...)` / `.truecolor(...)` 直接格式化 ANSI；全局 `set_override` 不会自动让这些格式器禁色。
> - `comfy-table` 8.0.1 的 TTY/style 控制不等同于本文的完整环境优先级；表格需显式接收 Off/On 策略。
>
> 因此本文所有输出示例都用 `paint()`；按实际目标流判断 TTY，并先裁决 `NO_COLOR`（非空）、`TERM=dumb`、`CLICOLOR=0` 与 CLI 开关。本文参考实现不调用 `set_override`，也不依赖 `supports-color` 的自动探测。

---

## 2. 配色表（Catppuccin Mocha / Latte）

| 语义 | 色名 | 深色 (Mocha) | 浅色 (Latte) | 用途 |
|------|------|-------------|-------------|------|
| 标题/强调 | `mauve` | `#cba6f7` | `#8839ef` | 紫色加粗，用于主标题、表头 |
| 正文 | `text` | `#cdd6f4` | `#4c4f69` | 默认文字（少用，多数用暗淡） |
| 暗淡 | `subtext0` | `#a6adc8` | `#6c6f85` | 次要信息、提示、说明 |
| 成功 | `green` | `#a6e3a1` | `#40a02b` | "OK"、完成提示 |
| 警告 | `peach` | `#fab387` | `#fe640b` | "!"、部分失败 |
| 错误 | `red` | `#f38ba8` | `#d20f39` | "X"、错误信息 |
| 路径/URL | `blue` | `#89b4fa` | `#1e66f5` | 文件路径、链接 |
| 数字/高亮 | `yellow` | `#f9e2af` | `#df8e1d` | 数字、计数、百分比 |
| 信息 | `sky` | `#89dceb` | `#04a5e5` | "i"、进度条描述 |
| 关键字 | `pink` | `#f5c2e7` | `#ea76cb` | 选项编号 `[1]`、关键参数名 |
| 链接 | `lavender` | `#b4befe` | `#7287fd` | 带下划线的 URL |

> 说明：Catppuccin 官方共有 **4 种口味**（Latte / Frappé / Macchiato / Mocha），每种口味 **26 个颜色**（实测 `catppuccin` 2.9.1 的 `PALETTE.mocha.colors` 迭代出 26 项）。
> 注意官方色名是 `subtext0` / `subtext1`，**没有 `subtext` 这个名字**——Go 版/Python 版文档里的 "Subtext" 实际都指 `subtext0`。
> `Flavor` 结构体上有 `dark: bool` 字段（实测 Latte 为 `false`，其余三个为 `true`），可用于自动选择。

---

## 3. 样式集合（`ui/styles.rs`）

官方 crate 的真实 API（实测 2.9.1）：

| 写法 | 结果 | 类型 |
|------|------|------|
| `PALETTE.mocha.colors.mauve.hex` | `"#cba6f7"` | `catppuccin::Hex`（**不是 `&str`**，需 `.to_string()`） |
| `PALETTE.mocha.colors.mauve.rgb` | `r=203, g=166, b=247` | `catppuccin::Rgb { r, g, b }`（`u8`） |
| `PALETTE.mocha.colors.mauve.hsl` | `h=267.0, s=0.84, l=0.81` | `catppuccin::Hsl { h, s, l }`（`f64`） |
| `PALETTE.mocha.colors.mauve.oklch` | — | `catppuccin::Oklch { l, c, h }`（`f64`） |
| `PALETTE["mocha"]` / `PALETTE[FlavorName::Mocha]` | 该口味 | `Flavor`（按 `FlavorName` 索引） |
| `PALETTE.mocha.colors[ColorName::Mauve]` | 该颜色 | `Color`（按 `ColorName` 索引） |

`Hex` 只实现了 `Display`（输出 `#{r:02x}{g:02x}{b:02x}`），**没有 `as_str()`，也没有 `FromStr`**。要拿 `&str` 就 `.to_string()`。

样式集合（语义名 → 官方色）：

| 样式 | 语义 | 色名 | 加粗 | 典型用途 |
|------|------|------|------|---------|
| `title_style()` | title | mauve | ✓ | 主标题、表头、章节标题 |
| `body_style()` | body | text | | 正文（少用） |
| `muted_style()` | muted | subtext0 | | 次要信息、提示、说明 |
| `success_style()` | success | green | ✓ | 成功消息 |
| `warn_style()` | warn | peach | ✓ | 警告消息 |
| `error_style()` | error | red | ✓ | 错误消息 |
| `path_style()` | path | blue | | 文件路径、URL |
| `number_style()` | number | yellow | | 数字、计数、百分比 |
| `info_style()` | info | sky | | 信息、进度条 |
| `keyword_style()` | keyword | pink | ✓ | 选项编号、关键字 |
| `link_style()` | link | lavender | ✓（+下划线） | 带下划线的链接 |

---

## 4. 符号前缀（色盲友好）

为避免色盲用户无法区分颜色，所有语义输出同时带符号前缀：

```rust
pub const SYM_SUCCESS: &str = "OK"; // 替代 ✓（部分终端不显示）
pub const SYM_FAIL: &str = "X";    // 替代 ✗
pub const SYM_WARN: &str = "!";    // 替代 ⚠
pub const SYM_INFO: &str = "i";    // 替代 ℹ
pub const SYM_ARROW: &str = "->";  // 替代 →
pub const SYM_BULLET: &str = "*";  // 替代 •
```

> 注：Unicode 符号 `✓ ✗ ⚠ ℹ` 在部分终端/字体缺字形，某些 CI 日志采集器会转成乱码，ASCII 替代跨平台兼容性最好。

---

## 5. 使用方法

### 5.1 输出函数（`ui/styles.rs`）

```rust
// ui/styles.rs
use std::env;
use std::io::IsTerminal;
use std::sync::atomic::{AtomicU8, Ordering};

use catppuccin::PALETTE;
use owo_colors::{OwoColorize, Style};

// ---- 颜色策略：统一优先级链，见第 5.3 节 ----

/// Auto：按实际输出流探测 TTY；Off：禁色（纯文本）；On：强制着色。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[repr(u8)]
pub enum ColorMode {
    Auto = 0,
    Off = 1,
    On = 2,
}

static COLOR_MODE: AtomicU8 = AtomicU8::new(ColorMode::Auto as u8);

pub fn color_mode() -> ColorMode {
    match COLOR_MODE.load(Ordering::Relaxed) {
        1 => ColorMode::Off,
        2 => ColorMode::On,
        _ => ColorMode::Auto,
    }
}

/// 输出目标流：颜色探测必须按"实际写入流"判断。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Stream {
    Stdout,
    Stderr,
}

impl Stream {
    fn is_terminal(self) -> bool {
        match self {
            Stream::Stdout => std::io::stdout().is_terminal(),
            Stream::Stderr => std::io::stderr().is_terminal(),
        }
    }
}

/// 按策略与目标流决定是否应用样式；禁色分支输出纯文本（零 ANSI）。
pub fn paint(text: &str, style: Style, stream: Stream) -> String {
    let colored = match color_mode() {
        ColorMode::Off => false,
        ColorMode::On => true,
        ColorMode::Auto => stream.is_terminal(),
    };
    if colored {
        text.style(style).to_string()
    } else {
        text.to_string()
    }
}

/// 双口味：深色 = Mocha，浅色 = Latte。
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum Theme {
    Mocha,
    Latte,
}

impl Theme {
    /// 从 `CLI_THEME` 读取；未设置时默认 Mocha。
    /// 也可由 CLI 参数 `--theme latte` 覆盖。
    pub fn current() -> Self {
        match env::var("CLI_THEME").unwrap_or_default().to_ascii_lowercase().as_str() {
            "latte" | "light" => Theme::Latte,
            _ => Theme::Mocha,
        }
    }

    /// 官方调色板里的口味数据。`Flavor` 是 `Copy`，可以直接返回值。
    fn flavor(self) -> catppuccin::Flavor {
        match self {
            Theme::Mocha => PALETTE.mocha,
            Theme::Latte => PALETTE.latte,
        }
    }
}

// ---- 语义样式：色值全部来自官方 crate ----

pub fn title_style() -> Style {
    let c = Theme::current().flavor().colors.mauve.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold()
}

pub fn body_style() -> Style {
    let c = Theme::current().flavor().colors.text.rgb;
    Style::new().truecolor(c.r, c.g, c.b)
}

pub fn muted_style() -> Style {
    let c = Theme::current().flavor().colors.subtext0.rgb;
    Style::new().truecolor(c.r, c.g, c.b)
}

pub fn success_style() -> Style {
    let c = Theme::current().flavor().colors.green.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold()
}

pub fn warn_style() -> Style {
    let c = Theme::current().flavor().colors.peach.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold()
}

pub fn error_style() -> Style {
    let c = Theme::current().flavor().colors.red.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold()
}

pub fn path_style() -> Style {
    let c = Theme::current().flavor().colors.blue.rgb;
    Style::new().truecolor(c.r, c.g, c.b)
}

pub fn number_style() -> Style {
    let c = Theme::current().flavor().colors.yellow.rgb;
    Style::new().truecolor(c.r, c.g, c.b)
}

pub fn info_style() -> Style {
    let c = Theme::current().flavor().colors.sky.rgb;
    Style::new().truecolor(c.r, c.g, c.b)
}

pub fn keyword_style() -> Style {
    let c = Theme::current().flavor().colors.pink.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold()
}

pub fn link_style() -> Style {
    let c = Theme::current().flavor().colors.lavender.rgb;
    Style::new().truecolor(c.r, c.g, c.b).bold().underline()
}

// ---- 输出函数 ----
// 每个输出位置都经过 paint()：禁色分支输出纯文本，不残留任何 ANSI。

/// 打印标题（stdout）。
pub fn print_title(msg: &str) {
    println!("{}", paint(msg, title_style(), Stream::Stdout));
}

/// 打印成功信息，自带 "OK" 前缀（stdout）。
pub fn print_success(msg: &str) {
    println!("{}", paint(&format!("{SYM_SUCCESS} {msg}"), success_style(), Stream::Stdout));
}

/// 打印警告信息，自带 "!" 前缀（stdout）。
pub fn print_warn(msg: &str) {
    println!("{}", paint(&format!("{SYM_WARN} {msg}"), warn_style(), Stream::Stdout));
}

/// 打印错误信息，自带 "X" 前缀（stderr）。
pub fn print_error(msg: &str) {
    eprintln!("{}", paint(&format!("{SYM_FAIL} {msg}"), error_style(), Stream::Stderr));
}

/// 打印信息，自带 "i" 前缀（stdout）。
pub fn print_info(msg: &str) {
    println!("{}", paint(&format!("{SYM_INFO} {msg}"), info_style(), Stream::Stdout));
}

/// 通用打印（数字、路径等）。动态内容经 `format!` 作为数据传入，不要拼进含 ANSI 的字符串。
pub fn print_styled(style: Style, text: &str) {
    println!("{}", paint(text, style, Stream::Stdout));
}
```

用法：

```rust
use ui::styles as ui;

fn main() {
    ui::init_color_policy(None); // 有 --color 参数时传入 Some("never"/"always"/"auto")
    ui::print_title("myapp 数据同步");
    ui::print_info("开始同步…");
    ui::print_success("同步完成");
    ui::print_error("远程仓库返回 502");
}
```

### 5.2 多行渲染注意事项

owo-colors 的 `Style` 把 ANSI 前缀/后缀包在**整个字符串**外侧（实测 `BoldDisplay` 的 `fmt` 写法是"前缀 + 内容 + `\x1b[0m`"），**不会**像 lipgloss 那样给每行补空格做等宽填充。所以多行内容直接传即可：

```rust
// 正确：整段一个样式，不会被填充；禁色时 paint() 输出纯文本
let body = format!("标题: {name}\n数值: {n}");
println!("{}", ui::paint(&body, ui::title_style(), ui::Stream::Stdout));
```

> 与 Go 版对比：lipgloss 的 `Render("line1\nline2")` 会把第二行用空格填到与第一行等宽，Rust 版无此问题。

### 5.3 颜色开关与环境变量（**必做**）

统一优先级链（SKILL.md 硬约束 3）：

`NO_COLOR`(存在且非空) > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR` / `CLICOLOR_FORCE` > 按实际输出流探测 TTY

高优先级禁色规则不能被低优先级强制颜色覆盖；颜色关闭后必须输出纯文本，不能残留 bold、underline 等任何 ANSI 序列。带 `truecolor` 的 `Style` 本身仍会格式化 ANSI，不能仅凭 TTY 检测或全局 override 推断 `.style(...)` 会自动变成纯文本。

```rust
// ui/styles.rs
/// 统一裁决颜色开关，结果存入 COLOR_MODE，供 paint()/表格等渲染层使用。
/// 必须在任何输出之前调用一次（通常在 main() 开头）。
/// color_arg 是解析后的 `--color` 参数值（None = 未提供）。
pub fn init_color_policy(color_arg: Option<&str>) {
    let var = |k: &str| std::env::var(k).ok();

    let mode =
        // 1) NO_COLOR 存在且非空即禁色（空值 NO_COLOR= 不应仅因存在就禁色）
        if var("NO_COLOR").is_some_and(|v| !v.is_empty()) {
            ColorMode::Off
        }
        // 2) TERM=dumb 是无能力终端，即使 FORCE_COLOR=1 也不能输出 ANSI
        else if var("TERM").is_some_and(|v| v.eq_ignore_ascii_case("dumb")) {
            ColorMode::Off
        }
        // 3) CLICOLOR=0 显式关闭
        else if var("CLICOLOR").is_some_and(|v| v == "0") {
            ColorMode::Off
        }
        // 4) --color=never / --color=always：位于禁色规则之后、强制变量之前
        else if color_arg == Some("never") {
            ColorMode::Off
        } else if color_arg == Some("always") {
            ColorMode::On
        }
        // 5) FORCE_COLOR / CLICOLOR_FORCE 非空且不为 "0" 时强制开启
        else if var("FORCE_COLOR").is_some_and(|v| !v.is_empty() && v != "0")
            || var("CLICOLOR_FORCE").is_some_and(|v| !v.is_empty() && v != "0")
        {
            ColorMode::On
        }
        // 6) 其余按实际输出流探测 TTY（paint() 内逐流判断）
        else {
            ColorMode::Auto
        };
    COLOR_MODE.store(mode as u8, Ordering::Relaxed);
}
```

`owo_colors::set_override(bool)` 是进程级全局开关，只影响 `if_supports_color(...)` 的颜色支持判断，不会改写 `.style(...)` 或 `.truecolor(...)` 的格式化输出。它也不会自动实现本节的优先级链。本文参考实现不调用 `set_override`，而由 `paint()` 按 `ColorMode` 显式决定是否生成样式；Auto 模式再按实际输出流用 `std::io::IsTerminal` 探测。

若项目改用 `if_supports_color`，须核对同一目标版本的 `owo-colors` 与 `supports-color` 行为。可在所有策略已裁决后对该单一输出调用条件 API；但如果需要区分 stdout/stderr、保证 `NO_COLOR=0` / 空值语义，或避免库版本差异，保留显式的纯文本/着色分支更直接。不要将 `set_override` 描述成本文 `paint()` 流程的组成步骤。

### 5.4 不要用 OSC 查询终端背景

`compat`-类的做法（lipgloss v2 的 `compat.HasDarkBackground`）会向终端写入 **OSC 11 背景色查询** + DA1 响应请求，并读取 stdin 应答。这属于"向终端写转义序列"，与本方案"只给自己的输出着色、不改终端"的边界冲突，也可能窃取用户已缓冲的 stdin 输入。

因此 Rust 版**不探测终端背景**，改用 `CLI_THEME` / `--theme` 显式切换。若确实需要自动探测，必须：① 在 `NO_COLOR` 存在时跳过（lipgloss v2 的 compat 也是这么做的）；② 只做 OSC 11 **查询**，绝不写 OSC 4/10/12 之类改色命令。

---

## 6. 边框样式（圆角）

Rust 没有开箱即用的圆角框组件，用 `unicode-width` 计算显示宽度后自己拼：

```rust
use unicode_width::UnicodeWidthStr;

const TL: &str = "╭"; // ╭ 左上
const TR: &str = "╮"; // ╮ 右上
const BL: &str = "╰"; // ╰ 左下
const BR: &str = "╯"; // ╯ 右下

/// 画一个圆角框。title 会叠在顶边框中央。
pub fn box_with_title(title: &str, body: &str, title_style: owo_colors::Style) -> String {
    let inner_width = body
        .lines()
        .map(|l| l.width())
        .max()
        .unwrap_or(0)
        .max(title.width() + 2);

    let pad = inner_width.saturating_sub(title.width() + 2);
    let left = pad / 2;
    let right = pad - left;

    let mut out = String::new();
    out.push_str(TL);
    out.push_str(&"─".repeat(left));
    out.push_str(&paint(&format!(" {title} "), title_style, Stream::Stdout));
    out.push_str(&"─".repeat(right));
    out.push_str(TR);
    out.push('\n');
    for line in body.lines() {
        out.push('│');
        out.push(' ');
        out.push_str(line);
        out.push_str(&" ".repeat(inner_width.saturating_sub(line.width())));
        out.push_str(" │\n");
    }
    out.push_str(BL);
    out.push_str(&"─".repeat(inner_width + 2));
    out.push_str(BR);
    out
}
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

1. **宽度必须用 `unicode_width`，不能用 `.len()`**：`"中文".len()` 是 6（字节数），`"中文".width()` 是 4（显示列数）。CJK、emoji、全角标点都算 2 列。
2. **按 char 切，不用 byte**：圆角字符 `╭` 是 3 字节 UTF-8，`top[..1]` 会切坏。要切就用 `chars().next()`。
3. **边框字形兜底**：`╭╮╰╯` 属于 Unicode Box Drawing 区块，现代等宽字体基本都有，但 Windows conhost 光栅字体、部分精简终端会缺字形。生产环境按第 7 节降级策略回退 ASCII 框 `+---+` / `|`，不要为个别平台单独造符号表。

---

## 7. 表格样式

用 `comfy-table`（`tty` feature 默认开启）：

```rust
use comfy_table::{Cell, Color, Table};

pub fn print_table(headers: &[&str], rows: &[Vec<String>]) {
    let mut table = Table::new();

    // 表头：紫色
    let t = Theme::current().flavor().colors.mauve.rgb;
    let header_cells: Vec<Cell> = headers
        .iter()
        .map(|h| Cell::new(h).fg(Color::Rgb { r: t.r, g: t.g, b: t.b }))
        .collect();
    table.set_header(header_cells);

    // 数据行：数字列黄色，其他默认
    let y = Theme::current().flavor().colors.yellow.rgb;
    for row in rows {
        let cells: Vec<Cell> = row
            .iter()
            .map(|v| {
                if v.trim().parse::<f64>().is_ok() {
                    Cell::new(v).fg(Color::Rgb { r: y.r, g: y.g, b: y.b })
                } else {
                    Cell::new(v)
                }
            })
            .collect();
        table.add_row(cells);
    }

    // comfy-table 8.x 没有 print_stdout()，靠 Display 输出
    println!("{table}");
}
```

> `comfy-table` 8.x 的 `Table` 没有 `header_mut()`，也没有 `print_stdout()`——表头样式只能在 `set_header()` 时用 `Cell::fg()` 指定，输出走 `println!("{table}")`（`impl Display for Table`）。
> `Cell::fg()` 的签名是 `pub fn fg(mut self, color: Color) -> Self`，`Color::Rgb { r, g, b }` 是 comfy-table 自己镜像的 crossterm 颜色枚举（三个字段都是 `u8`）。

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

> `comfy-table` 的 `should_style()` 只判断 TTY（源码：`enforce_styling` 或 `is_tty()`，不看 `NO_COLOR` / `CLICOLOR` / `TERM=dumb`），`is_tty()` 默认查 stdout，可用 `use_stderr()` 改查 stderr；而 `TERM=dumb` 的终端通常也是 TTY，所以禁色策略必须自己灌给表格（第 5.3 节的 `color_mode()`）：

```rust
pub fn print_table(headers: &[&str], rows: &[Vec<String>]) {
    let mut table = Table::new();
    // ...
    // 禁色策略（NO_COLOR / TERM=dumb / CLICOLOR=0 / --color=never）时强制无色；
    // --color=always 强制开启时反之（非 TTY 也上色）
    match color_mode() {
        ColorMode::Off => { table.force_no_tty(); }
        ColorMode::On => { table.enforce_styling(); }
        ColorMode::Auto => {} // 交给 comfy-table 自己的 TTY 探测
    }
    println!("{table}");
}
```

`comfy-table` 的 ASCII 预设（`ASCII_FULL` / `ASCII_FULL_CONDENSED`）可作为纯文本环境的边框兜底：

```rust
table.load_style(comfy_table::presets::ASCII_FULL);
```

> 注意方法名是 `load_style(&mut self, style: TableStyle)`，不是 `set_table_style`。

---

## 8. 进度条样式

自带轻量实现，无额外依赖；TTY 下原地重绘，非 TTY 下按节奏输出普通行：

```rust
use std::io::Write;

pub struct Progress {
    desc: String,
    total: usize,
    current: usize,
    bar_width: usize,
    tty: bool,
    color: bool,
    printed: usize,
    non_tty_every: usize,
}

impl Progress {
    pub fn new(desc: &str, total: usize) -> Self {
        // 以"实际写入流"（stderr）判断是否原地重绘与能否着色：
        // 若用 stdout 的状态判断，stdout|stderr 分离时会把 \r 碎片或 ANSI 写进日志
        let tty = std::io::stderr().is_terminal();
        let color = match color_mode() {
            ColorMode::Off => false,
            ColorMode::On => true,
            ColorMode::Auto => tty,
        };
        Self { desc: desc.to_string(), total: total.max(1), current: 0,
               bar_width: 24, tty, color, printed: 0, non_tty_every: 20 }
    }

    fn render(&self) -> String {
        let ratio = self.current as f64 / self.total as f64;
        let filled = (self.bar_width as f64 * ratio.min(1.0)) as usize;
        let bar = format!("{}{}", "█".repeat(filled), "░".repeat(self.bar_width - filled));
        let pct = format!("{:5.1}%", ratio * 100.0);
        let plain = format!("{} {} {}/{} {}",
            self.desc, bar, self.current, self.total, pct);
        if !self.color {
            return plain; // 禁色：纯文本，零 ANSI
        }
        format!("{} {} {}/{} {}",
            self.desc.style(info_style()),
            bar.style(success_style()),
            self.current.to_string().style(number_style()),
            self.total.to_string().style(number_style()),
            pct.style(keyword_style()))
    }

    pub fn update(&mut self, step: usize) {
        self.current = (self.current + step).min(self.total);
        let mut err = std::io::stderr();
        if self.tty {
            let _ = write!(err, "\r{}", self.render());
            let _ = err.flush();
        } else {
            self.printed += 1;
            if self.printed % self.non_tty_every == 0 || self.current == self.total {
                let _ = writeln!(err, "{}", self.render());
            }
        }
    }
}
```

用法：

```rust
let mut progress = ui::Progress::new("同步", 100);
for item in items {
    do_work(item);
    progress.update(1);
}
```

> **非 TTY 场景注意**：`\r` 回绘在管道、CI 日志里会留下大量碎片行。上面实现在检测到 **stderr 非 TTY** 时改为每 N 条打印一行以 `\n` 结尾的进度。
> 别用 stdout 的 TTY 状态判断 stderr 上的进度条：`myapp > log.txt`（stderr 仍是终端）适合原地重绘；`myapp 2> log.txt`（stderr 被重定向）必须走普通行。统一按"目标流"判断。
>
> 想用现成库可选 `indicatif` 0.18.6：它的 `ProgressDrawTarget::stderr()` 在**非 TTY 或 `TERM=dumb`** 时自动隐藏（实测 `src/draw_target.rs`：`if !term.is_term() || is_dumb() { ... }`），日志友好。

---

## 9. 效果示意（深色终端 Mocha 配色）

以下为通用示例程序的典型输出（`[x]` 标注实际渲染颜色）：

```
正常输出（深色终端 Mocha 配色）：
  [紫色加粗] myapp 数据同步
  [粉色加粗] workers=8
  [暗淡] 获取数据: -> https://example.com/
  [绿色加粗] OK 标签 (tags) 已同步
  ╭────────┬────────┬────────╮
  │ [紫色] slug │ [紫色] 名称 │ [紫色] 数量 │  ← 表头紫色
  ├────────┼────────┼────────┤
  │ docs   │ 文档   │ [黄色] 273 │              ← 数字黄色
  ╰────────┴────────┴────────╯
  [青色] i 开始同步…
  [绿色加粗] OK 同步完成
  [橙色加粗] ! 3 个条目缺少标签，已用默认值填充
  [红色加粗] X 远程仓库返回 502
```

---

## 10. 中文输出注意事项

1. **避免 `yellow` 当前景正文**：`#f9e2af` 在白底终端几乎不可见，CJK 笔画更密更糊。黄色仅用于数字、计数等少量高亮。
2. **避免 `green` + `red` 组合**：红绿色盲群体难区分，且亮度接近 —— 所以必须保留 `OK` / `X` 符号前缀。
3. **正文不要用纯色**：`#FF0000` / `#00FF00` 刺眼。Catppuccin 的降饱和粉彩对 CJK 更友好。
4. **Bold 对中文提升明显**：CJK 笔画细，bold 能显著增强小字号下可读性。
5. **对齐用 `unicode_width`**：`"中文".len() == 6` 但显示宽 4，直接拼接会错位。
6. **边框字形兜底**：`╭╮╰╯` 属于 Unicode Box Drawing 区块，老光栅字体/精简终端会缺字形，按第 7 节策略回退 ASCII。
7. **不要手拼 ANSI**：`owo-colors` 的 `Style` 负责生成转义序列；业务代码只管调 `style()`。手拼 `\x1b[38;2;r;g;bm` 会在降级时留下残留序列。

---

## 11. 健壮性清单（Robustness Checklist）

配色方案"在作者自己的终端好看"很容易，"在 CI、cron、老终端、Windows 上都正确"才是工程化的分水岭。以下按"必做 → 建议做"排序。

1. **颜色输出策略（必做）**：本文 `paint()` 负责按策略在纯文本与样式输出之间选择，并不探测 TrueColor / 256 色 / 16 色深度；允许着色时，`owo-colors` 的 `.truecolor(...)` 会发出 truecolor ANSI。若目标终端可能不支持 truecolor，需要另行实现能力检测/降级，并为其环境变量优先级写测试。无论颜色如何降级，成功/失败/警告都必须靠符号前缀和文字语义区分。
2. **环境变量约定（必做）**：统一优先级链：`NO_COLOR`（非空即禁色）> `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR` / `CLICOLOR_FORCE` > 按实际流探测 TTY。当前参考由 5.3 节 `init_color_policy()` 显式实现，不依赖第三方库探测。若改用 owo-colors `if_supports_color` 替代 API，须针对锁定的 `supports-color` 版本另核对环境变量语义；其行为不可直接当作本文实现的测试结果。
3. **非 TTY 输出（必做）**：管道、重定向、cron、CI 中默认关闭颜色与圆角边框。`supports-color` 的 `is_a_tty()` 用 `std::io::IsTerminal`（Rust 1.70+ 标准库，无需 `isatty` crate），`comfy-table` 用 `stdout().is_terminal()`。**注意 stdout 与 stderr 要分别判定**：进度条写 stderr，就用 `stderr().is_terminal()` 判断它能否原地重绘。
4. **表格库不认 NO_COLOR（必做）**：`comfy-table` 的 `should_style()` 只看 TTY（8.0.1 源码核实），必须自己按 `color_mode()` 调 `force_no_tty()` / `enforce_styling()`（第 7 节）。
5. **断管处理（建议）**：Rust 标准库在写入已关闭管道时返回 `ErrorKind::BrokenPipe`，默认会 panic 打印一段难看的错误。CLI 入口统一兜底：

   ```rust
   fn main() {
       if let Err(e) = run() {
           if e.kind() == std::io::ErrorKind::BrokenPipe {
               std::process::exit(0); // 静默退出
           }
           eprintln!("{}", e);
           std::process::exit(1);
       }
   }
   ```

   写自定义 writer（日志文件、socket）时同样必须检查写入错误。
6. **终端宽度与窄终端（建议）**：优先读 `COLUMNS`，其次 `terminal_size` crate 或 ioctl。宽度不足时截断（追加 `…`），不要让边框折行错位；CJK 宽度一律用 `unicode_width`。
7. **并发输出安全（建议）**：多线程直接写 stdout 会交错成乱码。约定：进度条仅由单一线程重绘；普通输出经带 `Mutex` 的输出函数。
8. **Windows 兼容（建议）**：Windows Terminal 无兼容问题；老 conhost 需要启用 VT 处理（`windows` crate 的 `ENABLE_VIRTUAL_TERMINAL_PROCESSING`）。真正的坑是老光栅字体缺 Box Drawing 字形，统一走第 7 节降级即可。
9. **发版测试矩阵（建议）**：至少覆盖 `TERM=dumb`、`NO_COLOR=1`、`NO_COLOR=0`、`FORCE_COLOR=1`、输出重定向到文件、`| head`、tmux（常被压到 256 色）、Windows Terminal、SSH 会话九种环境；每项检查无乱码、无残留转义序列、退出码正确。

---

## 12. 依赖清单

### 12.1 必需依赖

| 库 | 版本 | 用途 |
|----|------|------|
| `catppuccin` | 2.9.1（官方） | 官方调色板，色值唯一来源 |
| `owo-colors` | 4.4.0 | 样式渲染、真彩着色 |
| `unicode-width` | 0.2.3 | East Asian Width 计算，表格/边框对齐 |

```toml
[dependencies]
catppuccin = "2"
owo-colors = "4"  # 如改用 if_supports_color 条件 API，需要 features = ["supports-colors"]
unicode-width = "0.2"
```

> 参考实现用显式分支 + `std::io::IsTerminal` 裁决颜色，不需要 `supports-colors` feature。若使用 `if_supports_color`，启用 `supports-colors` 并核对 lockfile 中实际解析的 `supports-color` 版本。

工具链要求也必须核对：`owo-colors` 4.4.0 声明 Rust 1.83+；`comfy-table` 8.0.1 使用 Edition 2024 并声明 Rust 1.88+。仅有 Rust 1.75 不足以验证本文整套依赖，不能靠改低 edition 或忽略 MSRV 宣称验证通过。

### 12.2 可选依赖

| 库 | 版本 | 用途 |
|----|------|------|
| `comfy-table` | 8.0.1（feature `tty`，默认开） | 表格渲染（圆角 + CJK 宽度 + 非 TTY 无色） |
| `indicatif` | 0.18.6 | 现成进度条（非 TTY / `TERM=dumb` 自动隐藏） |
| `clap` | 4.x | CLI 参数解析（`--theme latte`），可自行实现 |
| `terminal_size` | 0.4.x | 终端尺寸检测（窄终端适配） |

---

## 13. 升级与生态

### 13.1 官方 crate 的能力与 feature

`catppuccin` 2.9.1 是 `no_std` crate（`#![no_std]` + `extern crate alloc`），**默认无任何 feature、零依赖**即可拿到完整调色板。可选 feature：

| feature | 用途 |
|---------|------|
| `ansi-term` | 给 `Color` 加 `ansi_paint()` 方法（返回 `ansi_term::ANSIGenericString`） |
| `ratatui` | `impl From<Color> for ratatui_core::style::Color`，可直接 `.fg(*color)` |
| `bevy` / `bevy-full` | 转 `bevy::prelude::Color` |
| `css-colors` | 转 `css_colors::RGB` / `HSL` |
| `iced` | 转 `iced_core::Color` / `Background` |
| `serde` | 调色板类型的 Serialize / Deserialize |

```toml
catppuccin = { version = "2", features = ["ratatui"] }
```

> 提示：官方包只负责色值，**语义映射仍由项目掌控**——哪个语义用哪个色，应由本方案自己定义。

### 13.2 Rust 生态替代库全景对照

| 库 | 最新版 | 真彩 | 非 TTY 自动降级 | 浅深自适应 | 定位 |
|----|--------|------|----------------|-----------|------|
| **owo-colors** | 4.4.0 | ✅ `Rgb` / `XtermColors` | ✅ 经 `supports-color` | ❌ | 零分配着色，本方案首选 |
| **console** | 0.16.6 | ✅ `Style::truecolor` | ✅ `colors_enabled()` | ❌ | 终端抽象 + 着色，API 偏重 |
| **anstyle** | 1.x | ✅ | ❌ 需自行判断 | ❌ | 底层 ANSI 样式类型，跨平台 |
| **anstream** | 1.x | ✅ | ✅ 自动剥 ANSI | ❌ | 面向流适配层 |
| **colored** | 3.x | ✅ | ✅ | ❌ | 老牌，API 简单但样式能力弱 |
| **catppuccin（官方）** | 2.9.1 | ✅ 26 色 × 4 口味 | — （只提供色值） | ❌ | 调色板单一来源，本方案已内置接入 |

关键实测细节：

- **`owo-colors` 不自带 TTY 判断**：所有着色方法（`.red()` / `.style(...)` / `.truecolor(...)`）都无条件输出 ANSI，颜色开关必须由 `init_color_policy()` + `paint()` 显式裁决（第 5.3 节）；`if_supports_color` 条件 API 需要 `supports-colors` feature。
- **`owo-colors` 的 `Rgb` 与 `catppuccin` 的 `Rgb` 是不同类型**：前者是元组结构体 `Rgb(u8,u8,u8)`，后者是具名结构体 `Rgb { r, g, b }`。转换时按字段取值重建。
- **`console` 的 `NO_COLOR` 判断比规范更严**：`NO_COLOR=`（空值）也会禁色，而 no-color.org 规定空值不生效。
- **浅深自适应全军覆没**：Rust 生态没有内置终端背景色探测，且可靠探测需要 OSC 11 查询（本方案明确不做）。要双口味就用显式开关。

### 13.3 周边生态（表格 / 进度条 / 日志）

| 用途 | 库 | 最新版 | 状态与取舍 |
|------|----|--------|-----------|
| 表格 | `comfy-table` | 8.0.1 | **推荐**：圆角、列宽自适应、CJK 宽度；注意它不看 `NO_COLOR`（第 7 节） |
| 表格 | `tabled` | 0.20.x | 风格丰富（Markdown/TSV/Rust 源码高亮），依赖较重 |
| 进度条 | `indicatif` | 0.18.6 | 非 TTY / `TERM=dumb` 自动隐藏，日志友好 |
| 进度条 | `pbr` / `progress-bar` | — | 轻量替代，功能少 |
| 日志 | `tracing` + `tracing-subscriber` | 0.3.x | 结构化日志；着色需自己接 ANSI |
| 日志 | `env_logger` | 0.11.x | 简单，但彩色输出能力弱 |

### 13.4 混用时的冲突点（重要）

1. **只留一个着色出口**：不要同时用 `owo-colors` 和 `console`/`colored`。前者生成的 ANSI 对后者的能力判断是盲的，混用会出现"判断说没颜色但序列还在"的情况。
2. **`comfy-table` 走 crossterm 的 ANSI**：它不经过 `owo-colors`，所以 `owo_colors::set_override(false)` 对它无效——必须自己 `force_no_tty()`（第 7 节）。
3. **不要在渲染期间修改全局颜色状态**：参考实现的 `ColorMode` 初始化后保持稳定；`owo_colors::set_override` 是另一套全局条件着色开关，本文的显式 `paint()` 路径不调用它。
4. **`--color` 开关插在优先级链中间**：统一优先级为 `NO_COLOR` > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR`/`CLICOLOR_FORCE` > TTY 探测，高优先级禁色规则不能被低优先级强制颜色覆盖。把解析后的 `--color` 值作为 `init_color_policy()` 的参数（第 5.3 节），不要把它放在所有环境变量判断之后单独裁决。

---

## 14. 扩展：添加新语义色

如需添加新颜色（如"路径"和"URL"分开），按以下步骤：

1. 在 `ui/styles.rs` 的样式区添加（色值仍从官方 crate 取，**不要硬编码 hex**）：

   ```rust
   pub fn link_style() -> Style {
       let c = Theme::current().flavor().colors.lavender.rgb;
       Style::new().truecolor(c.r, c.g, c.b).bold().underline()
   }
   ```

2. 在配色表（第 2 节）补一行，语义名保持语义化，不要用颜色名当函数名。

3. 使用：

   ```rust
   println!("{}", ui::paint("https://example.com", ui::link_style(), ui::Stream::Stdout));
   ```

---

## 15. 参考链接

**官方资源**

- Catppuccin 官方配色：https://catppuccin.com/palette/
- Catppuccin GitHub 仓库：https://github.com/catppuccin/catppuccin
- Catppuccin 调色板 JSON：https://github.com/catppuccin/palette/blob/main/palette.json
- Catppuccin Rust crate：https://crates.io/crates/catppuccin ｜ https://github.com/catppuccin/rust
- Catppuccin Go 库：https://pkg.go.dev/github.com/catppuccin/go
- Catppuccin Python 包：https://pypi.org/project/catppuccin/
- owo-colors：https://crates.io/crates/owo-colors ｜ https://github.com/owo-colors/owo-colors
- supports-color：https://crates.io/crates/supports-color ｜ https://github.com/zkat/supports-color
- console：https://crates.io/crates/console
- comfy-table：https://crates.io/crates/comfy-table ｜ https://github.com/nukesor/comfy-table
- indicatif：https://crates.io/crates/indicatif
- unicode-width：https://crates.io/crates/unicode-width
- East Asian Width（UAX #11）：https://www.unicode.org/reports/tr11/
- NO_COLOR 约定：https://no-color.org/
- CLICOLOR/CLICOLOR_FORCE 约定：https://bixense.com/clicolors/
- FORCE_COLOR 约定：https://force-color.org/
- Rust `std::io::IsTerminal`：https://doc.rust-lang.org/std/io/trait.IsTerminal.html

**社区资源**

- HelloGitHub 收录页：https://hellogithub.com/repository/catppuccin/catppuccin
- 终端主题收录站：https://terminals.voidpion.app/themes/catppuccin/

---

## 16. 与 Python / Go 版的对照表

| 能力 | Go 版 | Python 版 | Rust 版 |
|------|-------|-----------|---------|
| 官方调色板包 | `github.com/catppuccin/go` | `catppuccin` (PyPI) | `catppuccin` (crates.io) |
| 取色写法 | `catppuccin.Mocha.Mauve().Hex`（**字段**） | `PALETTE.mocha.colors.mauve.hex`（`str`） | `PALETTE.mocha.colors.mauve.hex`（`Hex` 类型，需 `.to_string()`） |
| 包名 / 别名 | 包名是 `catppuccingo`，需显式别名 | — | — |
| 浅深自适应 | `lipgloss.AdaptiveColor`（v1）/ `compat.AdaptiveColor`（v2） | 自建背景探测（python.md 未附实现） | **不做自动探测**，用 `CLI_THEME` / `--theme` |
| 样式引擎 | `lipgloss` | `rich` | `owo-colors` |
| 颜色降级 | v1 termenv / v2 colorprofile | rich 内置 `color_system="auto"` | `IsTerminal` + 应用层策略；不自动降颜色深度 |
| 强制颜色 | `lipgloss.SetColorProfile(TrueColor)`（仅 v1）/ v2 设 `lipgloss.Writer.Profile` | `Console(force_terminal=True)` | `ColorMode::On`（`--color=always` / `FORCE_COLOR`，经 `init_color_policy`） |
| `NO_COLOR` 策略 | Go termenv/colorprofile：原生规则随版本而异，需应用层裁决 | Rich：`no_color` 只剥色、零 ANSI 用 `color_system=None` | Rust 本文 `paint()` 显式分支；替代条件 API 需按所选 supports-color 版本另查 |
| 表格 | `go-pretty/v6/table` | `rich.table.Table` | `comfy-table`（**只看 TTY，不看 NO_COLOR**） |
| 进度条 | 自行实现 `█`/`░` | 自行实现或 `rich.progress` | 自行实现或 `indicatif`（非 TTY 自动隐藏） |
| 边框 | `lipgloss.RoundedBorder()` + 手工拼标题 | `rich.box.ROUNDED` + `Panel(title_align="center")` | `unicode-width` 手工拼 |
| 宽度计算 | `lipgloss.Width()` / `runewidth` | `rich.cells.cell_len()` | `unicode_width::UnicodeWidthStr::width()` |
| TTY 检测 | `go-isatty` | `sys.stdout.isatty()` | `std::io::IsTerminal`（标准库） |
| 多行渲染 | 需自行拆分（lipgloss padding 问题） | `Text` 原生支持 | 整段一个样式，无 padding 问题 |
| markup 注入 | 无此问题（`Render` 不解析标记） | **有**：`print("report[final].txt")` 静默变 `report.txt`，`print("path[/]x")` 抛 `MarkupError` | 无此问题 |
| 断管处理 | 默认 SIGPIPE 结束 | 需捕获 `BrokenPipeError` | 需处理 `ErrorKind::BrokenPipe` |
| 依赖数 | 4–6 个 | 1 个（`rich`）+ 可选 `catppuccin` | 3 个必需（`catppuccin` / `owo-colors` / `unicode-width`） |

---

*AI生成*
