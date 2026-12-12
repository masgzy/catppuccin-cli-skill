# Python CLI 终端配色方案通用文档

> 参考版本：catppuccin 3.0.0 / rich 15.0.0
> 5.3 节的 Rich 环境行为表与字节级示例已在 2026-12-12 用 rich 15.0.0 实测核实；其余版本相关行为仍需按所选版本的官方文档、源码和包元数据核对。本文示例是片段，本文未附可直接复制的 `ui/styles.py` 实现。

> 基于 **Catppuccin** 配色（Mocha 深色 + Latte 浅色双口味）
> 使用 **rich** 展示终端样式；具体颜色策略应由项目实现并按目标版本验证
> 本文提供设计说明和局部示例，不包含可直接复制的 `ui/styles.py` 完整实现
> 本文先按 `rich` 已存在或用户明确选择 Rich 的路径展开。项目缺少 Rich 时，按下方依赖决策询问用户；用户选择免依赖后，使用标准库输出片段，不安装第三方包。

## Python 依赖决策（先于实现）

检查项目的 `pyproject.toml`、requirements 文件、Pipfile 与 lockfile：

1. 已有 `rich`：复用当前依赖，按本文件 Rich 路径实现，不新增 `rich` 或 `colorama`。
2. 没有 `rich`：调用用户提问工具，询问选择“标准库，不增加依赖”或“新增 Rich”。不根据项目规模、个人偏好或自动判断替用户选 Rich。
3. 用户明确选择其中一项后按其选择继续。若运行环境没有提问工具且用户未说明，默认使用标准库并说明未引入依赖。
4. `catppuccin` Python 包是另一项独立依赖。已有则可复用；没有则使用带 palette 版本和颜色名注释的常量，除非用户明确选择增加该包。
5. 表格、宽字符对齐和进度条也可能需要额外库；将这些需求单独列入提问选项，不要因为着色就一并加入 Rich。

### 标准库实现片段（无第三方依赖）

由应用参数解析器把 `--color=auto|always|never` 转为 `color_mode`。关闭优先级与 Skill 总规则一致。stdout / stderr 分别传入，不能只检查 `sys.stdout.isatty()`。

```python
import os
from typing import TextIO, Tuple

# Catppuccin palette v1.8.0；Mocha green / Latte green。
MOCHA_GREEN = (166, 227, 161)
LATTE_GREEN = (64, 160, 43)


def color_enabled(stream: TextIO, color_mode: str = "auto") -> bool:
    env = os.environ
    if env.get("NO_COLOR", "") != "":
        return False
    if env.get("TERM", "").lower() == "dumb":
        return False
    if env.get("CLICOLOR", "") == "0":
        return False
    if color_mode == "never":
        return False
    if color_mode == "always":
        return True
    if any(env.get(key, "") not in ("", "0")
           for key in ("FORCE_COLOR", "CLICOLOR_FORCE")):
        return True
    return stream.isatty()


def write_status(stream: TextIO, prefix: str, message: str,
                 rgb: Tuple[int, int, int], *, enabled: bool) -> None:
    # 用户内容只作为数据输出；不接收用户提供的 ANSI 色码。
    if enabled:
        r, g, b = rgb
        stream.write(f"\x1b[1;38;2;{r};{g};{b}m{prefix} {message}\x1b[0m\n")
    else:
        stream.write(f"{prefix} {message}\n")
```

Python 的 ANSI helper 只适用于基础着色。标准库不提供终端列宽/表格 API；若需要这些能力，先问用户是否接受额外依赖，或采用不对齐的简单文本布局。

---

## 1. 设计原则

1. **深浅终端自适应**：按终端背景在 Mocha（深）/ Latte（浅）两套色值间切换。rich 本身不提供背景探测；若项目需要自动切换，需自行设计并验证（常见输入：`CLI_THEME` 参数、`COLORFGBG`、各平台外观 API），本文不提供其实现
2. **中文（CJK）友好**：避免纯黄/纯青作前景色（CJK 笔画密集，高饱和色易糊），配合 ASCII 符号前缀（`OK` `X` `!` `i`）增强色盲可读性
3. **降饱和粉彩**：使用 Catppuccin 的 `#a6e3a1` 而非纯 `#00FF00`，深浅终端下都不刺眼
4. **语义清晰**：10 种语义色（标题/正文/暗淡/成功/警告/错误/路径/数字/信息/链接）+ 1 个关键字色，所有输出通过语义样式而非裸颜色调用

> Python 版与 Go 版的一处关键差异：rich 本身不提供通用的终端背景色探测 API。若项目需要自动切换 Mocha/Latte，应自行设计并验证背景检测与运行时主题切换；本文只提供设计思路，未附实现代码。

---

## 2. 配色表（Catppuccin Mocha / Latte）

| 语义 | 变量名 | 深色 (Mocha) | 浅色 (Latte) | 用途 |
|------|--------|------------|------------|------|
| 标题/强调 | `mauve` | `#cba6f7` | `#8839ef` | 紫色加粗，用于主标题、表头 |
| 正文 | `text` | `#cdd6f4` | `#4c4f69` | 默认文字（少用，多数用暗色） |
| 暗淡 | `subtext` | `#a6adc8` | `#6c6f85` | 次要信息、提示、说明 |
| 成功 | `green` | `#a6e3a1` | `#40a02b` | "OK"、完成提示 |
| 警告 | `peach` | `#fab387` | `#fe640b` | "WARN"、部分失败 |
| 错误 | `red` | `#f38ba8` | `#d20f39` | "FAIL"、错误信息 |
| 路径/URL | `blue` | `#89b4fa` | `#1e66f5` | 文件路径、链接 |
| 数字/高亮 | `yellow` | `#f9e2af` | `#df8e1d` | 数字、计数、百分比 |
| 信息 | `sky` | `#89dceb` | `#04a5e5` | "INFO"、进度条描述 |
| 关键字 | `pink` | `#f5c2e7` | `#ea76cb` | 选项编号 `[1]`、关键参数名 |
| 链接（扩展） | `lavender` | `#b4befe` | `#7287fd` | 带下划线的 URL |

> 说明：Catppuccin 官方共有 **4 种口味**（Latte / Frappé / Macchiato / Mocha），每种口味 26 个颜色。本文档选取 Mocha（深）与 Latte（浅）做双口味自适应，覆盖绝大多数深底/白底终端。如需支持中间色调，参考第 13 节生态。

代码里用 `Palette` 数据类承载：

```python
@dataclass(frozen=True)
class Palette:
    mauve: str; text: str; subtext: str; green: str; peach: str
    red: str; blue: str; yellow: str; sky: str; pink: str; lavender: str

MOCHA = Palette(mauve="#cba6f7", text="#cdd6f4", ...)
LATTE = Palette(mauve="#8839ef", text="#4c4f69", ...)
```

---

## 3. 样式集合（`ui/styles.py`）

每个颜色对应一个 `rich.style.Style`，命名规则 `XXX_STYLE`（同时保留 Go 版 CamelCase 别名，便于从 lipgloss 代码平移）：

| 样式 | 颜色 | 加粗 | 典型用途 |
|------|------|------|---------|
| `TITLE_STYLE` | mauve | ✓ | 主标题、表头、章节标题 |
| `BODY_STYLE` | text | | 正文（少用） |
| `DIM_STYLE` | subtext | | 次要信息、提示、说明 |
| `SUCCESS_STYLE` | green | ✓ | 成功消息 |
| `WARN_STYLE` | peach | ✓ | 警告消息 |
| `ERROR_STYLE` | red | ✓ | 错误消息 |
| `PATH_STYLE` | blue | | 文件路径、URL |
| `NUMBER_STYLE` | yellow | | 数字、计数 |
| `INFO_STYLE` | sky | | 信息、进度条 |
| `KEYWORD_STYLE` | pink | ✓ | 选项编号、关键字 |
| `LINK_STYLE` | lavender | | 带下划线的链接 |

```python
# 颜色取自第 2 节的 MOCHA / LATTE（Catppuccin palette v1.8.0 官方数据），flavor 切换时重建。
# 官方色名是 subtext0 / subtext1，没有 "subtext" 这个名字；"暗淡"语义固定用 subtext0。
def _style(color: str, bold: bool = False, underline: bool = False) -> Style:
    return Style(color=color, bold=bold, underline=underline)

TITLE_STYLE   = _style(MOCHA.mauve, bold=True)
DIM_STYLE     = _style(MOCHA.subtext)
SUCCESS_STYLE = _style(MOCHA.green, bold=True)
# ... 其余同上
```

---

## 4. 符号前缀（色盲友好）

为避免色盲用户无法区分颜色，所有语义输出同时带符号前缀：

```python
SYM_SUCCESS = "OK"   # 替代 ✓（部分终端不显示）
SYM_FAIL    = "X"    # 替代 ✗
SYM_WARN    = "!"    # 替代 ⚠
SYM_INFO    = "i"    # 替代 ℹ
SYM_ARROW   = "->"   # 替代 →
SYM_BULLET  = "*"    # 替代 •
```

> 注：原计划用 Unicode 符号 `✓ ✗ ⚠ ℹ`，但部分终端/字体缺字形，且某些环境（如部分 CI 日志采集器）会把它们转成乱码，改用 ASCII 替代，跨平台兼容性最好。

---

## 5. 使用方法

### 5.1 输出函数

`ui.print_styled(...)` 等名称仅用于说明一种项目封装方式；本文没有提供对应模块实现。动态文本应作为 `Text` 内容传入，避免 Rich 将普通字符串按 markup 解析。

```python
ui.print_styled(ui.ERROR_STYLE, "X 必须指定参数")     # 默认输出到 stdout
ui.print_styled(ui.ERROR_STYLE, "X 必须指定参数", stderr=True)  # 走 stderr
ui.printf(ui.INFO_STYLE, "共 %d 个", n)                # 格式化输出
ui.print_styled(ui.TITLE_STYLE, "标题")                # 自动换行
ui.print_success("同步完成")                            # 自带 "OK" 前缀
ui.print_warn("3 个条目缺少标签")                        # 自带 "!" 前缀
ui.print_error("远程仓库返回 502")                      # 自带 "X" 前缀，走 stderr
```

### 5.2 多行渲染注意事项

lipgloss 的 `Render()` 会给多行内容加 padding 使其等宽，直接 `Render("line1\nline2")` 会让第二行被填充空格。rich 没有这个问题：`Text` 逐行排版，不做等宽填充。

```python
# 正确：内部走 Text，多行安全
ui.print_styled(ui.TITLE_STYLE, f"标题: {name}\n数值: {n}")

# 错误：字符串直传会被 rich 当 markup 解析，遇到 [ 会炸
ui.console.print(f"标题: {name}")      # ❌
```

### 5.3 颜色开关与环境变量

Rich 的环境变量与输出行为取决于版本及 Console 配置。下表结论用 **rich 15.0.0** 实测（2026-12-12，`Console(_environ=...)` 显式控制环境、字节级核对；TTY 场景另用 `os.openpty` 伪终端实测），升级后需重新验证：

| 变量 | 行为（rich 15.0.0 实测） |
|------|------------------------|
| `NO_COLOR` 非空 | 自动置 `no_color=True`：颜色被剥、**bold 等属性残留**。判据是 `environ.get("NO_COLOR", "") != ""`，所以 `NO_COLOR=0` 也禁色、`NO_COLOR=`（空值）不禁色——与硬约束 3 的"非空即禁色、空值不因存在而禁色"一致 |
| `NO_COLOR` + `FORCE_COLOR` 并存 | `FORCE_COLOR` 非空会让 `is_terminal` 变 True、按 `TERM` 检出 color_system，但 `no_color=True` 仍剥颜色——结果是**只剩 bold 等属性残留，并非零 ANSI**（实测 `Text("X", Style(color="#f38ba8", bold=True))` → `'\x1b[1mX\x1b[0m'`） |
| `FORCE_COLOR` 空值或 `"0"` | Rich 15.0.0 对空值返回 `is_terminal=False`，对 `"0"` 返回 True；两者都短路真实 TTY 探测。项目约定它们不代表强制着色；`_make_console` 在此分支使用公开 `force_terminal=stream.isatty()`，按当前 stdout/stderr 流恢复 auto |
| 非 TTY（管道/重定向，且 `FORCE_COLOR` 未设置） | `_detect_color_system()` 直接返回 `None`，**根本不生成** ANSI 序列（不是"剥离"） |
| `TERM=dumb` | `is_dumb_terminal` 为真 → `color_system=None` → 不输出任何样式。**压过 `FORCE_COLOR` 与 `force_terminal=True`**（实测 `TERM=dumb` + `FORCE_COLOR=1` 零 ANSI） |
| `CLICOLOR` / `CLICOLOR_FORCE` | rich 完全不识别，需应用层自行补齐（见下） |
| `TTY_COMPATIBLE` / `TTY_INTERACTIVE` | rich 15.x 额外识别的探测开关（`0`/`1`），常规项目可不依赖 |

对照：`--color=always` 的等价实现是 `Console(force_terminal=True, color_system="truecolor")`，实测输出形如 `'\x1b[1;38;2;243;139;168mX\x1b[0m'`（bold 与颜色合并进同一 SGR 序列）；而 `--color=never` 的**零 ANSI** 实现是 `Console(color_system=None)`——`no_color=True` 会残留 bold，`color_system=None` 才是纯文本。

Rich 不会替项目实施本文件规定的完整优先级。若项目接受 `CLICOLOR` / `CLICOLOR_FORCE`，应在创建 Console 前显式裁决，并确认对 stdout、stderr 分别生效；本文只列策略片段，不附 `ui/styles.py` 实现：

```python
import os
import sys
from rich.console import Console

def _make_console(stderr: bool = False, color_mode: str = "auto") -> Console:
    # color_mode 由参数解析器把 --color=auto|never|always 归一化后传入
    env = os.environ
    no_color = (env.get("NO_COLOR", "") != "") or env.get("CLICOLOR", "") == "0"
    force = (env.get("FORCE_COLOR", "") not in ("", "0")
             or env.get("CLICOLOR_FORCE", "") not in ("", "0"))

    stream = sys.stderr if stderr else sys.stdout
    # 始终绑定当前实际输出流，并显式固定 auto 的 TTY 结果；Rich 自身的
    # FORCE_COLOR / TTY_COMPATIBLE 不会覆盖项目的 FORCE_COLOR / CLI 裁决。
    kwargs = {"file": stream, "force_terminal": stream.isatty()}
    if no_color or color_mode == "never":
        # NO_COLOR / CLICOLOR=0 / --color=never：零 ANSI 路径
        # no_color=True 只剥颜色、bold 会残留；color_system=None 才是纯文本
        kwargs["color_system"] = None
    elif env.get("TERM", "").lower() == "dumb":
        kwargs["color_system"] = None      # TERM=dumb 是无能力终端，压过 FORCE_COLOR
    elif color_mode == "always" or force:
        kwargs["force_terminal"] = True    # 只有更高优先级关闭规则未命中时才允许强制
        kwargs["color_system"] = "truecolor"
    # Auto 使用上面的实际流 isatty()；不让 Rich 的 FORCE_COLOR 或
    # TTY_COMPATIBLE 再覆盖项目裁决，不修改全局环境或使用私有 API。
    return Console(**kwargs)

console     = _make_console(stderr=False)
err_console = _make_console(stderr=True)
```

优先级（与 Skill 总规则一致）：**`NO_COLOR` > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `CLICOLOR_FORCE` / `FORCE_COLOR` > 自动探测**。

> `TERM=dumb` 的分支**必须排在 `force` 分支之前**，否则 `TERM=dumb FORCE_COLOR=1` 会漏出转义序列——rich 内置的 `_detect_color_system()` 也是把 dumb 排在 force 之前的（`is_dumb_terminal → color_system=None`），这里显式对齐以便叠加 `--color` 与 `CLICOLOR*`。完整优先级链与 Go/Rust 版的统一口径见 SKILL.md 硬约束 3。

> **"禁色" ≠ "零 ANSI 残留"**：rich 的 `no_color` 只剥离颜色序列，**bold / underline / italic 等属性会保留**（rich 15.0.0 实测：`no_color` + `force_terminal` 下 `[bold red]X[/bold red]` 输出 `'\x1b[1mX\x1b[0m'`）。日志、CI 产物这类要求"纯文本无转义"的场景，要么像上面 `_make_console` 那样走 `color_system=None`（零 ANSI），要么把样式属性一并去掉——降级时改用**不带任何属性**的样式（注意必须走 `Text` 传值；内联 markup 标签优先级更高，仍会带上样式）：

> ```python
> def _style(color: str, bold: bool = False, underline: bool = False) -> Style:
>     if console.no_color:
>         return Style()          # 降级为无属性 → 零 ANSI
>     return Style(color=color, bold=bold, underline=underline)

> # 用法：始终走 Text 传值
> console.print(Text("X 远程仓库返回 502", style=_style(MOCHA.red, bold=True)))
> ```

> 实测（rich 15.0.0）：降级时 `Text("X", style=Style())` → `'X\n'`（无转义）；`no_color` 降级走 `Style(color=..., bold=True)` → `'\x1b[1mX\x1b[0m\n'`（bold 残留）；正常 `color_system="truecolor"` → `'\x1b[1;38;2;243;139;168mX\x1b[0m\n'`。

---

## 6. 边框样式（圆角）

用 `rich.panel.Panel` 画圆角框，标题居中叠在顶边框上：

```python
from rich.panel import Panel
from rich.text import Text

panel = Panel(
    Text("line1\nline2", style=ui.BODY_STYLE),
    title=Text("标题", style=ui.TITLE_STYLE),
    title_align="center",
    box=ui.pick_box(),
    border_style=ui.TITLE_STYLE,
    padding=(0, 2),
)
ui.console.print(panel)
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

1. **不需要手工切 rune**：Go 版按 `[]rune(top)[0]` 切角是因为要自己拼标题横线；rich 的 `title_align="center"` 直接把标题渲染在顶边框中央，CJK 宽度由 rich 内部按 East Asian Width 计算，不需要 `len()` 或 `runewidth`
2. **CJK 宽度由 rich 保证**：`rich.cells.cell_len("中文")` 返回 4，`len("中文")` 返回 2——任何对齐需求都应改用 `cell_len`：

```python
from rich.cells import cell_len

def display_width(text: str) -> int:
    return cell_len(text)          # 等价于 rich.cells.cell_len

def truncate(text: str, width: int, ellipsis: str = "…") -> str:
    if display_width(text) <= width:
        return text
    limit = width - display_width(ellipsis)
    out, used = [], 0
    for ch in text:
        w = display_width(ch)
        if used + w > limit:
            break
        out.append(ch); used += w
    return "".join(out) + ellipsis
```

---

## 7. 表格样式（圆角）

用 `rich.table.Table` + `rich.box`：

```python
from rich.table import Table
from rich.text import Text

table = Table(
    box=ui.pick_box(),
    header_style=ui.TITLE_STYLE,     # 表头紫色加粗
    border_style=ui.DIM_STYLE,
    title="标签",
    title_style=ui.TITLE_STYLE,
    title_justify="left",
    expand=False,
)
for header in ["名称", "标识", "链接", "数量"]:
    table.add_column(header)

for row in rows:
    cells = []
    for i, cell in enumerate(row):
        text = str(cell)
        is_number = _NUM_RE.match(text.strip()) is not None   # 自动识别数字列
        cells.append(Text(text, style=ui.NUMBER_STYLE if is_number else None))
    table.add_row(*cells)

ui.console.print(table)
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

圆角字形 `╭╮╰╯` 在老终端与部分 Windows 光栅字体下可能缺失或错位。与颜色降级同理：仅在输出环境确认良好时使用圆角，否则回退方角（`┌┐└┘─│`，所有终端必备）：

```python
from rich import box as rich_box

def pick_box() -> rich_box.Box:
    env = os.environ
    if not console.is_terminal:
        return rich_box.SQUARE        # 管道/重定向：纯文本环境
    if env.get("NO_COLOR") or env.get("CLICOLOR", "") == "0":
        return rich_box.SQUARE        # 降级环境：字形兜底
    if env.get("TERM", "").lower() in ("dumb", "unknown"):
        return rich_box.SQUARE        # 无能力终端
    return rich_box.ROUNDED           # 现代交互终端：圆角
```

---

## 8. 进度条样式

自带轻量实现，无额外依赖；TTY 下原地重绘，非 TTY 下按节奏输出普通行：

```python
class Progress:
    def __init__(self, desc, total, *, bar_width=24, stream=None, non_tty_every=20):
        self.desc, self.total = desc, max(int(total), 0)
        self.current = 0
        self.bar_width = bar_width
        self.stream = stream or sys.stderr
        self.non_tty_every = max(int(non_tty_every), 1)
        # 以"实际写入流"判断是否原地重绘：进度条写 stderr，
        # 若用 stdout 的 TTY 状态判断，stdout|stderr 分离时会把 \r 碎片写进日志
        try:
            self._tty = bool(self.stream.isatty())
        except Exception:
            self._tty = False
        self._printed = 0
        self._final_written = False
        self._closed = False

    def _render(self, rate=None):
        ratio = self.current / self.total if self.total else 1.0
        filled = int(self.bar_width * min(ratio, 1.0))
        bar = "█" * filled + "░" * (self.bar_width - filled)
        pct = f"{ratio * 100:5.1f}%"
        rate_text = f" {rate:.1f}it/s" if rate is not None else ""
        return f"{self.desc} {bar} {self.current}/{self.total} {pct}{rate_text}"

    def update(self, step=1, rate=None):
        self.current = min(self.current + step, self.total) if self.total \
            else self.current + step
        if self._tty:
            self.stream.write("\r" + self._render(rate)); self.stream.flush()
        else:
            self._printed += 1
            if self._printed % self.non_tty_every == 0 or self.current == self.total:
                self.stream.write(self._render(rate) + "\n"); self.stream.flush()

    def close(self, rate=None):
        ...
```

用法：

```python
progress = ui.Progress("同步", total=100)
for item in items:
    do_work(item)
    progress.update(1)
progress.close()
```

> **非 TTY 场景注意**：`\r` 回绘在管道、CI 日志里会留下大量碎片行。上面实现在检测到 **实际写入流**（stderr）非 TTY 时改为：每 N 条记录打印一行以 `\n` 结尾的进度，且结束时不重复打印末行。判定方式见第 11 节健壮性清单第 3 条。
>
> ⚠️ **别用 stdout 的 TTY 状态判断 stderr 上的进度条**：`myapp > log.txt`（stderr 仍是终端）适合原地重绘；而 `myapp 2> log.txt`（stderr 被重定向）就必须走普通行。统一按"目标流"判断，两种情况都正确。
>
> 如果想要分栏进度（描述 / 条 / 百分比 / 速率分离），可直接用 rich 自带的 `rich.progress.Progress` + `BarColumn`，但它对非 TTY 的输出策略与上面不同，需要自行测试。

---

## 9. 效果示意（深色终端 Mocha 配色）

以下为通用示例程序的典型输出（`[x]` 标注实际渲染颜色）：

```
正常输出（深色终端 Mocha 配色）：
  [紫色加粗] myapp 数据同步
  [粉色加粗] workers=8
  [粉色加粗] 模式=goroutine
  [暗淡] 获取数据: -> https://example.com/
  [绿色加粗] OK 标签 (tags) 已同步
  ╭────────┬────────┬────────╮
  │ [紫色] slug │ [紫色] 名称 │ [紫色] 数量 │  ← 表头紫色加粗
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

1. **避免 `yellow` 当前景正文**：`#f9e2af` 在白底终端几乎不可见，CJK 笔画更密更糊。黄色仅用于数字、计数等少量高亮
2. **避免 `green` + `red` 组合**：红绿色盲群体（约占男性 8%）难区分，且亮度接近 —— 所以必须保留 `OK` / `X` 符号前缀
3. **正文不要用纯色**：`#FF0000` / `#00FF00` 刺眼且浅色终端灼眼。Catppuccin 的降饱和粉彩对 CJK 更友好
4. **Bold 对中文提升明显**：CJK 笔画细，`bold=True` 能显著增强小字号下可读性
5. **对齐用 `cell_len()`**：中文字符显示宽 2，`len("中文") == 2` 但显示宽 4，直接拼接会错位
6. **边框字形兜底**：`╭╮╰╯` 属于 Unicode Box Drawing 区块，现代等宽字体基本都有，但 Windows conhost 光栅字体、部分精简终端会缺字形。生产环境按第 7 节降级策略回退 `SQUARE`，不要为个别平台单独造符号
7. **markup 安全**：rich 的方括号语法与中文标点 `【】` 无关，但英文数据里的 `[1]`、`[error]` 会被当标记。统一用 `Text` 传值（第 5.1 节）
8. **不要用 f-string 拼样式**：rich 的样式名在字符串里写 `"[bold red]xx[/]"` 容易拼错，用 `Style` 对象或 `Text(style=...)` 更安全

---

## 11. 健壮性清单（Robustness Checklist）

配色方案"在作者自己的终端好看"很容易，"在 CI、cron、老终端、Windows 上都正确"才是工程化的分水岭。以下清单按"必做 → 建议做"排序，新项目上线前建议逐项自查。

1. **颜色降级链路（必做）**：rich 会自动完成 TrueColor → 256 色 → 16 色 → 无色的降级（`color_system="auto"`，依据 `COLORTERM` / `TERM` 判断），但"自动"不等于"正确"。需在 `TERM=xterm`、`TERM=xterm-256color`、`TERM=dumb` 下实测，确认成功/失败/警告在单色下仍可分辨——这正是第 4 节符号前缀的设计意图：颜色只是增强，语义绝不依赖颜色。
2. **环境变量约定（必做）**：统一优先级链：`NO_COLOR`（非空即禁色，rich 内置且判据一致）> `TERM=dumb`（rich 内置，压过强制）> `CLICOLOR=0`（rich 不认，需自行补齐）> `--color=never` > `--color=always` > `FORCE_COLOR` / `CLICOLOR_FORCE`（rich 只认 `FORCE_COLOR`，且**只要存在就接管** TTY 探测：非空上色、`"0"` 也算非空、空值反而判为非终端，需应用层把两者都过滤掉，见 5.3 的 `_make_console`）> 按流探测 TTY。`NO_COLOR` 压倒 `CLICOLOR_FORCE` 与 `--color=always`——本文档的 `_make_console()` 已按此实现。
3. **非 TTY 输出（必做）**：管道、重定向、cron、CI 中默认关闭颜色与圆角边框。rich 会自动剥离 ANSI 序列，但**圆角字形不会自动剥离**——必须自己按 `pick_box()` 的逻辑回退 `SQUARE`。写日志文件的输出永远纯文本，不留任何转义序列。判定用 `sys.stdout.isatty()`（Windows 终端与 Git Bash/MSYS 均可正常返回）。**注意 stdout 与 stderr 要分别判定**：进度条写 stderr，就用 `sys.stderr.isatty()` 判断它能否原地重绘。
4. **BrokenPipeError / EPIPE（建议）**：`myapp | head -n 1` 场景下游提前退出，Python 会抛 `BrokenPipeError` 并打印一段难看的 traceback。CLI 入口统一兜底：

   ```python
   try:
       main()
   except BrokenPipeError:
       # 静默退出，避免 Python 打印 "Exception ignored" 噪音
       os.dup2(os.open(os.devnull, os.O_WRONLY), sys.stdout.fileno())
       sys.exit(0)
   ```

   写自定义 writer（日志文件、socket）时同样必须检查写入错误。
5. **终端宽度与窄终端（建议）**：rich 的 `console.width` 已自动处理 `COLUMNS` 环境变量与 ioctl 宽度，表格超出时默认换行/截断。需要精确控制时用 `ui.truncate(text, width)`，宽度一律用 `cell_len()` 计算（第 10 节第 5 条）。
6. **并发输出安全（建议）**：多线程直接写 stdout 会交错成乱码。约定：进度条仅由单一线程重绘；普通输出经带互斥锁的 `print_styled()`（内部有 `threading.RLock`）。`Style` 对象不可变、可并发使用，风险只在写入端。异步场景（asyncio）另需注意不要在事件循环里直接写同步流。
7. **Windows 兼容（建议）**：rich 在 Windows 上自动启用 VT 处理（老 conhost 通过 colorama 兼容），Windows Terminal 无兼容问题；真正的坑是老光栅字体缺 Box Drawing 字形，统一走第 7 节降级即可，不要为 Windows 单独维护一套符号表。
8. **发版测试矩阵（建议）**：至少覆盖 `TERM=dumb`、`NO_COLOR=1`、`FORCE_COLOR=1`、输出重定向到文件、`| head`、tmux（常被压到 256 色）、Windows Terminal、SSH 会话八种环境；每项检查无乱码、无残留转义序列、退出码正确。

---

## 12. 依赖清单

### 12.1 Rich（条件依赖）

- 项目依赖清单已有 `rich`：复用现有版本，不重复增加声明。
- 项目尚未依赖 `rich`：先使用用户提问工具，在“标准库、不增加依赖”和“新增 Rich”之间征求选择；收到选择前不添加依赖，也不输出无条件安装命令。
- 只有用户选择新增后，才把 Rich 加入项目的正确依赖清单并更新 lockfile；是否安装由用户的项目流程决定。

Rich 的必需与可选依赖以所选版本的包元数据为准；`wcwidth`、`pygments`、`colorama` 是否直接或间接安装，不应仅凭此处列表推定。背景探测、边框选择、进度条和截断是否需要额外依赖，取决于项目实际实现。

### 12.2 Catppuccin 调色板（可选）

若选择 PyPI 上的 `catppuccin` 包，应先核对所选版本的 Python 要求、API 与包元数据。也可将官方 palette JSON 的特定版本作为常量来源，并在项目中记录其版本；本文不声称存在自动回退集成或完整的 `_BUILTIN_HEX` 实现。

---

## 13. 升级与生态

### 13.1 rich 的版本与能力

| 能力 | 说明 |
|------|------|
| 颜色降级 | `Console(color_system="auto")` 按 `COLORTERM`/`TERM` 自动选择 truecolor / 256 / 16 色 |
| 非 TTY（无 `FORCE_COLOR`） | 不生成 ANSI（`color_system=None`），纯文本输出；不是事后剥离 |
| 宽度 | `console.width` 自动读取 `COLUMNS` 与 ioctl |
| 边框 | `rich.box` 内置 20+ 种框型（`ROUNDED` / `SQUARE` / `HEAVY` / `DOUBLE` …） |
| 表格 | `rich.table.Table` 支持列对齐、样式、行样式、footer |
| 其它 | `rich.progress`、`rich.prompt`、`rich.logging`、`rich.traceback`、`rich.syntax` 均可直接复用 |

升级 rich 时重点回归：颜色降级表现、表格列宽算法、进度条在非 TTY 下的输出。

### 13.2 Catppuccin 调色板包

Catppuccin 调色板是否有适合项目的 Python 包、其安装名、API、Python 版本要求和 extras，应按当前选定版本的官方项目页面与包元数据核实。核实后可使用该 API 作为色值来源；否则可从固定版本的官方 `palette.json` 生成或复制所需常量，并注明版本及色名。

本文不附完整 `ui/styles.py`，也未实现“安装包优先、内置常量回退”或 `COLOR_SOURCE` 查询接口。无论采用哪种色值来源，语义映射仍由项目自行定义。

---

## 14. Python 生态替代库全景对照

本节仅列出常见候选库和大致用途，不是当前版本测评或排名。具体 API、依赖、颜色降级和维护状态均需核对项目选定版本的官方文档与包元数据；本轮未运行这些库的对比测试。

### 14.1 常见候选

| 需求 | 可评估的候选 | 核对重点 |
|------|--------------|----------|
| 富文本、表格、进度与提示 | `rich` | 依赖及 markup 处理、TTY 与环境变量策略 |
| 项目已使用 CLI 框架 | `click` / `typer` | 框架版本的着色 API 与降级行为 |
| 简单字符串着色 | `termcolor` 等轻量库 | 支持色彩格式、`NO_COLOR` 和非 TTY 行为 |
| Windows 控制台兼容 | `colorama` | 目标系统与终端的初始化方式 |
| 全屏交互 TUI | `textual` / `prompt_toolkit` | 依赖规模与交互模型 |

选择前应以项目需求和具体版本的文档为准，不据此表假定某个库支持 Catppuccin hex、某种环境变量优先级或“零依赖”。

### 14.2 混用时的注意事项

多个组件若分别生成 ANSI 或各自判断终端能力，可能出现重复样式或降级不一致。确定单一输出策略，并为每个输出流验证 `NO_COLOR`、强制颜色和非 TTY 行为。日志、表格、进度条等第三方组件可能有独立策略，逐一核对。

### 14.3 周边生态（表格 / 进度条 / 日志）

以下只列候选项目，不表示对其当前版本、维护状态或输出行为的测评。引入前检查项目现有依赖与锁文件，并核对目标版本的官方文档。

| 用途 | 可评估的候选 | 选择前核对 |
|------|--------------|------------|
| 表格 | `rich.table`、`prettytable`、`terminaltables` | CJK 列宽、控制字符处理、颜色策略、依赖数量 |
| 进度条 | `rich.progress`、`tqdm`、`alive-progress` | 非 TTY 输出、目标流 TTY、日志模式与依赖成本 |
| 日志 | `logging`、`colorlog`、`loguru`、Rich `RichHandler` | 是否同时已有日志框架、输出 stream、格式与颜色裁决 |

选择时先复用项目已安装的组件。若没有适合的库而需求确实需要额外能力，按本文件开头“Python 依赖决策”询问用户；基础终端消息可用标准库 helper。

### 14.4 混用时的冲突点（重要）

1. **不要让 rich 和 termcolor/colorama 同时负责着色**：rich 只认自己 Console 的 `no_color` 设置，外部插入的 ANSI 序列会被当成普通文本原样打印或被错误计数。选一个出口。
2. **colorama 不要和 rich 同用**（Windows）：rich 自己处理 VT 启用，colorama 再包一层会造成双重包裹与状态混乱。要么用 colorama 不要 rich，要么用 rich 不要 `colorama.init()`。
3. **click.secho 与 rich 各有各的颜色判断**：click 在非 TTY 时 strip，rich 也会剥，两套规则不同源，`NO_COLOR` 的效果可能不一致。统一走一个 `Console`。
4. **日志库同理**：colorlog / loguru 自己发 ANSI，不会被 rich 的 Console 感知。要么日志也走 rich 的 `RichHandler`，要么把日志流单独配置。
5. **`--color` 开关插在优先级链中间**：统一优先级为 `NO_COLOR` > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR` / `CLICOLOR_FORCE` > TTY 探测，高优先级禁色规则不能被低优先级强制颜色覆盖。rich 的 `auto` 探测已内置，`--color=always` 用 `force_terminal=True`、`--color=never` 用 `color_system=None` 实现（见 5.3 的 `_make_console`）。

### 14.5 依赖成本

| 方案 | 新增运行时依赖 | 适用 |
|------|----------------|------|
| Rich 已是项目依赖 | 无新增依赖 | 需要表格、进度、交互或富文本 |
| 用户选择新增 Rich | Rich 及所选版本元数据声明的依赖 | 确认需要其渲染能力且接受依赖维护成本 |
| 标准库 ANSI helper | 无 | 基础消息着色、希望保持 Python 环境依赖不变 |

> Python 依赖通常由运行环境或打包工具单独解析与携带；不要假定它会像某些编译型项目依赖那样自动并入单个原生二进制。先检查项目现状并询问用户，再决定是否扩展依赖。

---

## 15. 扩展：添加新语义色

如需添加新颜色（如"路径"和"URL"分开），按以下步骤：

1. 在 `ui/styles.py` 的调色板区添加字段与取值：

   ```python
   @dataclass(frozen=True)
   class Palette:
       ...
       lavender: str

   MOCHA = Palette(..., lavender="#b4befe")
   LATTE = Palette(..., lavender="#7287fd")
   ```

2. 在样式集合区添加：

   ```python
   LINK_STYLE = _style(MOCHA.lavender, underline=True)
   ```

   若还要支持运行时切换 flavor，需同步在项目的主题重建逻辑里重建该样式（本文未附实现）。

3. 使用：

   ```python
   ui.print_styled(ui.LINK_STYLE, "https://example.com")
   ```

---

## 16. 参考链接

**官方资源**

- Catppuccin 官方配色：https://catppuccin.com/palette/
- Catppuccin GitHub 仓库：https://github.com/catppuccin/catppuccin
- Catppuccin 调色板 JSON：https://github.com/catppuccin/catppuccin/blob/main/palette.json
- rich 文档：https://rich.readthedocs.io/
- rich GitHub：https://github.com/Textualize/rich
- rich API（Console / Style / Table / Panel）：https://rich.readthedocs.io/en/stable/reference/
- rich 表格指南：https://rich.readthedocs.io/en/stable/tables.html
- East Asian Width（UAX #11）：https://www.unicode.org/reports/tr11/
- NO_COLOR 约定：https://no-color.org/
- CLICOLOR/CLICOLOR_FORCE 约定：https://bixense.com/clicolors/
- FORCE_COLOR 约定：https://force-color.org/
- wcwidth：https://pypi.org/project/wcwidth/

**替代库（本方案未采用，但可按需选型）**

- termcolor：https://pypi.org/project/termcolor/ ｜ https://github.com/termcolor/termcolor
- colorama：https://pypi.org/project/colorama/ ｜ https://github.com/tartley/colorama
- ansicolors：https://pypi.org/project/ansicolors/
- crayons：https://pypi.org/project/crayons/
- click（style / secho）：https://pypi.org/project/click/
- typer：https://pypi.org/project/typer/
- tqdm：https://pypi.org/project/tqdm/
- alive-progress：https://pypi.org/project/alive-progress/
- prettytable：https://pypi.org/project/prettytable/
- terminaltables：https://pypi.org/project/terminaltables/
- colorlog：https://pypi.org/project/colorlog/
- loguru：https://pypi.org/project/loguru/
- textual（TUI）：https://pypi.org/project/textual/
- prompt-toolkit：https://pypi.org/project/prompt-toolkit/

**社区资源**

- HelloGitHub 收录页：https://hellogithub.com/repository/catppuccin/catppuccin
- 终端主题收录站：https://terminals.voidpion.app/themes/catppuccin/
- Catppuccin 官方 Python 包：https://pypi.org/project/catppuccin/

---

## 17. 与 Go 版的对照表

| 能力 | Go 版 | Python 版 |
|------|-------|----------|
| 样式引擎 | `lipgloss` | `rich`（`rich.style.Style`） |
| 浅/深自适应 | `lipgloss.AdaptiveColor{Light, Dark}`（v1）/ `compat.AdaptiveColor`（v2） | 自建背景探测（本文未附实现）+ `Palette` 双取值 + 运行时重建样式 |
| 手动切主题 | 改代码 | `CLI_THEME=dark\|light` 环境变量或参数 |
| 颜色降级 | termenv / colorprofile | rich 内置 `color_system="auto"` |
| 强制颜色 | `lipgloss.SetColorProfile(TrueColor)` | `Console(force_terminal=True, color_system="truecolor")` |
| 环境变量 | `NO_COLOR` / `CLICOLOR_FORCE` | rich 支持 `NO_COLOR` / `FORCE_COLOR`；`CLICOLOR*` 需自行补齐 |
| 边框 | `lipgloss.RoundedBorder()` + 手工拼标题 | `rich.box.ROUNDED` + `Panel(title_align="center")` |
| 表格 | `go-pretty/v6/table` | `rich.table.Table` |
| 宽度计算 | `lipgloss.Width()` / `runewidth` | `rich.cells.cell_len()` / `wcwidth` |
| TTY 检测 | `go-isatty` | `sys.stdout.isatty()` / `console.is_terminal` |
| 多行渲染 | 需自行拆分（lipgloss padding 问题） | `Text` 原生支持，无需处理 |
| markup 安全 | 无此问题 | **需注意**：用 `Text` 传值，勿用裸字符串 |
| 进度条 | 自行实现 `█`/`░` | 自行实现或用 `rich.progress` |
| 断管处理 | 默认 SIGPIPE 结束 | 需捕获 `BrokenPipeError` |
| 色值来源 | 官方 `github.com/catppuccin/go` 或带版本注释的常量 | 常量（注明 palette 版本与色名）+ 可选接入官方 `catppuccin` PyPI 包（3.0.0 实测 `PALETTE.mocha.colors.mauve.hex == "#cba6f7"`，26 色） |
| 依赖数 | 4–6 个 | 1 个（`rich`），可选 `catppuccin` |

---

## 18. 按依赖分支开始

- **项目已有 Rich**：复用现有依赖和版本；从本文件的 Rich 片段按需实现。本文没有提供完整 `ui/styles.py` 文件，不能按旧版项目树示例直接复制。
- **项目没有 Rich**：先使用提问工具询问用户选择标准库方案或新增 Rich；选择标准库时从本文件「标准库实现片段（无第三方依赖）」一节的 ANSI helper 开始。
- 只有用户明确选择新增 Rich 后，才修改项目的依赖声明；不要把安装命令作为默认步骤。
- `catppuccin` palette 包独立处理。项目已有时复用，否则使用已注明 palette 版本和色名的常量，除非用户另行选择增加该包。


