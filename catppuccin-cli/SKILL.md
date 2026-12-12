---
name: catppuccin-cli
description: 在为 CLI 程序生成终端配色代码时使用。遵循 Catppuccin palette 来源、语义化颜色、TTY 与 NO_COLOR 降级规则。支持 Python、Go、Rust、POSIX Shell、Bash/Zsh、PowerShell、C、C++、Perl、Ruby、Node.js/TypeScript、Lua。
---

# Catppuccin CLI 配色

本 Skill 文档依据 Catppuccin 官方 palette 编写。项目指令和文档采用 CC BY 4.0，许可文本见本目录 `LICENSE`；Catppuccin 调色板及名称属于上游项目，其 MIT 许可副本见 `LICENSES/Catppuccin-MIT.txt`。本 Skill 与 Catppuccin 官方组织无隶属或背书关系。

## 何时使用

用户要求以下任一事项时：
- "给 CLI 加 Catppuccin 配色"
- "终端输出用 Mocha / Latte"
- "让这个命令行工具的颜色好看一点 / 统一一点"
- 生成或修改 CLI 输出代码（表格、进度条、日志、提示信息）

## 硬约束（违反即返工）

1. **颜色必须以官方 palette 为单一来源，禁止随意硬编码色值。**
   - Python: `from catppuccin import PALETTE` → `PALETTE.mocha.colors.mauve.hex`（`str`，如 `"#cba6f7"`）
   - Go: `import catppuccin "github.com/catppuccin/go"` → `catppuccin.Mocha.Mauve().Hex`（**是字段，不是方法**；包默认名是 `catppuccingo`，务必显式别名）
   - Rust: `catppuccin::PALETTE.mocha.colors.mauve.hex` → `Hex` 类型，需 `.to_string()` 才得到 `"#cba6f7"`
   - 若该语言没有可用官方包，从官方 `palette.json` 生成/复制常量，并在常量旁标注 palette 版本与色名；不要伪称第三方/自定义常量为官方包 API。
2. **必须支持 Mocha（深）/ Latte（浅）双口味**，通过参数或环境变量切换，不写死单一 flavor。
3. **必须处理三种降级，且自己实现优先级链**（顺序固定，违反即返工）：
   `NO_COLOR`(存在且非空) > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR`/`CLICOLOR_FORCE` > 自动探测(TTY)
   - `TERM=dumb` 判为"无能力终端"：**即使 `FORCE_COLOR=1` 也不能输出 ANSI**（dumb 终端渲染不了转义序列）。rich 的内置行为就是这样（`is_dumb_terminal` → `color_system=None`，rich 15.0.0 实测：`TERM=dumb` + `FORCE_COLOR=1` 零 ANSI）。**不要把 dumb 判断写在 force 分支之后**，否则 `TERM=dumb FORCE_COLOR=1` 会漏出转义序列。
   - 降级后语义不得依赖颜色，必须保留 ASCII 符号前缀。
4. **必须用语义名组织代码**（`success` / `error` / `title` …），不要用颜色名（`green` / `red` / `mauve`）当变量名或函数名。
5. **动态内容必须走安全传值**，防止 markup 注入：
   - Python + rich：用 `Text(...)` 传值，避免用户数据被 `console.print` 按 markup 解析。
   - Go + lipgloss：用 `style.Render(...)` 包裹，禁止手拼 ANSI。
   - Rust：用 `format!` / `write!` 传值给样式函数，禁止把数据拼进含 ANSI 的字符串。
6. **不要引入终端调色板注入**（OSC 4/10/11/12 的**写入**类转义，即改写终端配色）。本 skill 的范围是"程序自己输出文本时着色"，不是修改终端主题。
7. **Go 必须区分 lipgloss 主版本**：
   - v1 `github.com/charmbracelet/lipgloss`：样式自带 renderer，非 TTY 自动输出纯文本。
   - v2 `charm.land/lipgloss/v2`：`Style.Render()` **不感知终端**，必须经 `lipgloss.Writer` / `lipgloss.Fprint` / `colorprofile.NewWriter` 写出，否则管道里会残留 ANSI。v2 已删除 `SetColorProfile`，`lipgloss.AdaptiveColor` 迁到 `charm.land/lipgloss/v2/compat`。
8. **不要假设第三方库替你处理 `NO_COLOR` 优先级**：各库的环境变量行为可能不同，应用层按硬约束 3 裁决，并检查实际输出流。
9. **减少未经用户选择的依赖决策**：Python、Node.js/TypeScript、Ruby 等项目先检查 manifest 与 lockfile；已有满足需求的库时复用。没有时，能调用用户提问工具就先提供“标准库/不新增依赖”和“新增依赖”选项，按用户选择实施。无提问工具且用户未表态时，采用标准库路径并说明，不擅自加包。Bash/Zsh、PowerShell、Perl、Lua 参考中的平台或内置 API 优先于额外依赖；Lua 无 TTY API 时遵循其参考说明询问或默认无色。

## 语义 → 颜色映射

固定使用下表，不要自行发明映射（色名取自官方 `palette.json`，共 26 色）：

| 语义 | Catppuccin 色名 | 用途 | 符号前缀 |
|------|----------------|------|---------|
| title / accent | mauve | 主标题、表头 | 无 |
| success | green | 成功 | `OK` |
| warn | peach | 警告 | `!` |
| error | red | 错误 | `X` |
| path / url | blue | 文件路径、链接 | 无 |
| number | yellow | 数字、计数、百分比 | 无 |
| info | sky | 信息、进度描述 | `i` |
| keyword | pink | 选项编号、参数名 | 无 |
| muted | subtext0 | 次要信息、提示 | 无 |
| link | lavender | 带下划线的 URL | 无 |

- 官方 palette 里**没有** `subtext` 这个色名，只有 `subtext0` 与 `subtext1`；"暗淡"语义固定用 `subtext0`。
- 符号前缀用 ASCII，不用 `✓ ✗ ⚠ ℹ`（部分终端缺字形、CI 日志会转乱码）。

## 最小模板

以下仅示意结构，**完整可用写法以 references 为准**。

### Python（依赖分支优先）

先检查项目的依赖清单与相关 lockfile（如 `pyproject.toml`、requirements 文件、Pipfile）。

1. 项目已有 `rich`：直接使用项目当前 Rich 依赖和 API，读取 `references/python.md` 的 Rich 路径。
2. 项目没有 `rich`：不要自行加依赖。使用可用的用户提问工具询问用户，提供“标准库实现，不增加依赖”和“新增 Rich 依赖”两个选项；用户选定后再按该路径生成方案。
3. 用户已明确要求无新依赖或指定 Rich 时，遵循用户选择，不重复提问。
4. 若执行环境没有用户提问工具、且用户没有表明偏好，采用标准库方案以保持依赖不变，并明确说明这个默认选择，等用户要求时再切换。
5. `catppuccin` Python palette 包也是额外依赖：项目已有时可复用；项目没有时勿顺手添加，改用带官方 palette 版本与色名注释的 RGB/hex 常量。

Rich 分支示例（仅用于项目已有 Rich 或用户明确选 Rich）：

```python
from rich.console import Console
from rich.text import Text

# 值取自 Catppuccin palette v1.8.0，Mocha green；无 palette 包时保留来源注释。
SUCCESS_COLOR = "#a6e3a1"
console = _make_console()  # 按 references/python.md 5.3 的策略创建，不使用裸 Console 默认策略

def success(message: str) -> None:
    console.print(Text(f"OK {message}", style=SUCCESS_COLOR))
```

标准库分支遵循 `references/python.md` 中的 ANSI/TTY 与环境变量策略，不引入 Rich、Colorama 或 Catppuccin Python 包。


### Go（lipgloss v2）

```go
import (
    "fmt"
    catppuccin "github.com/catppuccin/go"
    "charm.land/lipgloss/v2"
)

// .Hex 是字段不是方法；Mocha/Frappe/Macchiato/Latte 是 Flavor 接口值
var SuccessStyle = lipgloss.NewStyle().Bold(true).
    Foreground(lipgloss.Color(catppuccin.Mocha.Green().Hex))

func Success(msg string) {
    fmt.Fprintln(StdoutW, SuccessStyle.Render("OK " + msg)) // StdoutW 由 go.md 的 InitColorOutput 按策略配置
}
```

### Rust（catppuccin + owo-colors）

```rust
use catppuccin::PALETTE;
use owo_colors::Style;

let c = PALETTE.mocha.colors.green.rgb;   // catppuccin::Rgb { r, g, b }（u8）
let style = Style::new().truecolor(c.r, c.g, c.b).bold();
// 颜色开关由应用按硬约束 3 裁决（rust.md 第 5.3 节的 init_color_policy + paint）
println!("{}", ui::paint(msg, style, ui::Stream::Stdout)); // 禁色时输出纯文本
```

Rust 注意：`owo_colors::set_override()` 只影响 `if_supports_color(...)` 的判断，不影响 `.style(...)` / `.truecolor(...)` 直接格式化（4.4.0 源码核实）；且它背后的 supports-color 把 FORCE 排在 NO_COLOR 之前，`NO_COLOR="0"` 与 `NO_COLOR=""` 的判定也与硬约束 3 相反。参考做法是应用层显式裁决 + `paint()` 无色分支，不依赖第三方库的探测语义。

## 语言选择

- Python → 读 `references/python.md`
- Go → 读 `references/go.md`
- Rust → 读 `references/rust.md`
- POSIX Shell → 读 `references/sh.md`
- Bash / Zsh → 读 `references/bash.md`
- PowerShell → 读 `references/powershell.md`
- C → 读 `references/c.md`
- C++ → 读 `references/cpp.md`
- Perl → 读 `references/perl.md`
- Ruby → 读 `references/ruby.md`
- Node.js / TypeScript → 读 `references/node.md`
- Lua → 读 `references/lua.md`
- 其他语言 → 按本文件硬约束生成，然后提示用户补对应 reference

**只读当前语言那一份 reference**，不要一次读完所有 reference。

## 生成代码后的自检

交付代码前逐项确认：

- [ ] 色值来源是已存在/用户选定的官方 palette 包；没有包时使用注明 palette 版本和色名的官方数据常量
- [ ] flavor 可通过参数/环境变量切换
- [ ] `NO_COLOR` / 非 TTY / `TERM=dumb` 三者有明确处理，优先级链按硬约束 3 实现（尤其 `TERM=dumb` 不被 `FORCE_COLOR` 绕过）
- [ ] 语义输出带 ASCII 符号前缀（`OK` / `X` / `!` / `i`）
- [ ] 降级后**零 ANSI 残留**（注意 rich 的 `no_color` 只剥颜色、仍保留 bold；零 ANSI 可用 `color_system=None`；Go v2 colorprofile 在 ASCII profile 下同样保留 bold，需把 `Writer.Profile` 设为 `NoTTY` 或改用无属性样式）
- [ ] 用户数据没有直接拼进样式字符串
- [ ] 没有引入 OSC 写入类转义序列
- [ ] Go 项目确认了 lipgloss 主版本，且非 TTY 下不会残留 ANSI

## 新增语言适配流程

用户要求支持新语言时：

1. 先读 `references/python.md` 与 `references/go.md` 作为结构范式。
2. 核实该语言是否有 Catppuccin 官方运行时包；有则使用并记录真实 API。没有则以官方 `palette.json` 为色值单一来源，使用版本标注的常量，不伪称存在官方包。
3. 按同样原则生成 `references/<lang>.md`：覆盖设计原则、配色映射、输出函数、降级与依赖；边框、表格、进度条等按该语言生态实际支持情况编写，未覆盖时标注适用边界。
4. 必须包含：palette 来源/API 或带版本来源的常量、NO_COLOR/TTY/TERM=dumb 降级、CJK 宽度处理、动态文本注入安全。
5. 在本文件「语言选择」中加一行。
