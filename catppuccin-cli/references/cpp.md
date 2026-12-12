# C++ CLI 配色（Catppuccin）

> 目标：C++17+ 命令行程序。示例使用标准库负责格式化与输出，平台层负责 TTY 检测；不强制引入 fmt 或专用终端库。颜色值对应 Catppuccin 官方 `palette.json` v1.8.0。

## 1. 规则

- 用 `CLI_THEME=mocha|latte` 或 `--theme` 明确选择双口味；不通过 OSC 查询背景。
- 语义色使用固定映射：title/mauve、success/green、warn/peach、error/red、path/blue、number/yellow、info/sky、keyword/pink、muted/subtext0、link/lavender。
- 颜色策略优先级：非空 `NO_COLOR` > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR`/`CLICOLOR_FORCE` > 实际输出流的 TTY 自动探测。
- 数据内容通过流插入或格式化参数传递；禁止把用户数据拼进格式模板或 ANSI 控制序列。
- 关闭颜色时仍输出 `OK`、`!`、`X`、`i` 等 ASCII 语义前缀。

## 2. 轻量实现

```cpp
#include <cstdlib>
#include <iostream>
#include <string_view>

#ifdef _WIN32
#  include <io.h>
#  define isatty _isatty
#  define fileno _fileno
#else
#  include <unistd.h>
#endif

enum class ColorMode { automatic, always, never };
struct Rgb { unsigned char r, g, b; };

// 为 std::cout / std::cerr 分别传递对应文件描述符。
bool color_enabled(int fd, ColorMode mode) {
    if (const char* v = std::getenv("NO_COLOR"); v && *v) return false;
    if (const char* v = std::getenv("TERM"); v && std::string_view(v) == "dumb") return false;
    if (const char* v = std::getenv("CLICOLOR"); v && std::string_view(v) == "0") return false;
    if (mode == ColorMode::never) return false;
    if (mode == ColorMode::always) return true;
    if (const char* v = std::getenv("FORCE_COLOR"); v && *v && std::string_view(v) != "0") return true;
    if (const char* v = std::getenv("CLICOLOR_FORCE"); v && *v && std::string_view(v) != "0") return true;
    return isatty(fd) != 0;
}

void print_status(std::ostream& out, int fd, std::string_view prefix,
                  Rgb color, std::string_view message, ColorMode mode) {
    if (color_enabled(fd, mode))
        out << "\033[1;38;2;" << unsigned(color.r) << ';' << unsigned(color.g)
            << ';' << unsigned(color.b) << 'm' << prefix << " " << message << "\033[0m\n";
    else
        out << prefix << " " << message << '\n';
}

// 官方 palette.json v1.8.0：Mocha green #a6e3a1。
constexpr Rgb mocha_green{166, 227, 161};
```

调用时用 `STDOUT_FILENO` / `STDERR_FILENO`（Windows 使用 `_fileno(stdout)` / `_fileno(stderr)`），分别检测目标流。命令行解析器将 `--color=auto|always|never` 转为 `ColorMode`，并为 Mocha/Latte 和各语义维护常量表。环境变量和 CLI 参数只读取，不用作格式串。

## 3. 第三方库选型

| 方案 | 何时选 | 注意事项 |
|------|--------|---------|
| 标准库 + 上述小型 helper | 只需少量彩色消息，追求低依赖 | 负责自行维护 TTY、Windows VT、颜色策略与语义映射 |
| `fmt` / `{fmt}` | 项目已使用 fmt，需要格式化 API 或样式组合 | `fmt::print(fg(fmt::rgb(...)), ...)` 可表达 RGB；终端能力探测和完整开关优先级仍需应用层负责 |
| `FTXUI` | 需要全屏交互 TUI、控件与事件循环 | 依赖和架构成本较高；为几条 CLI 消息单独引入通常不划算 |

Catppuccin 官方 palette 目前为 palette 数据源；不要假设存在 C++ 官方 API 包。直接使用 palette JSON 对应的 RGB 常量时，在常量附近标注 JSON 版本及色名，升级时通过对照 palette JSON 更新。

## 4. 平台与中文注意事项

- POSIX 使用 `isatty(fd)`；Windows 使用 `_isatty(fd)` 并通过 Win32 `SetConsoleMode` 为控制台启用 VT。保存并恢复原控制台 mode，操作失败时关闭颜色。重定向到文件时不启用 VT。
- `std::string::size()` 返回字节数，不是终端列宽。CJK 表格使用 `utf8proc`、`wcwidth` 封装或 UI 库宽度 API；不需要表格时避免自行填充对齐。
- 只对已知 RGB 数值生成 `38;2;r;g;b`，不要把环境变量、用户输入或任意字符串写进 ESC 序列。
- `NO_COLOR=` 为空时不禁色；`NO_COLOR=0` 是非空值，按规范禁色。`TERM=dumb` 高于所有强制开启选项。
- stdout/stderr 各自检测。进度刷新仅在其实际目标流支持 TTY 时使用 `\r`；管道中输出有节制的换行进度。

## 5. 参考

- 官方 palette JSON：<https://github.com/catppuccin/palette/blob/main/palette.json>
- `{fmt}` 文档：<https://fmt.dev/latest/api/>
- FTXUI：<https://github.com/ArthurSonzogni/FTXUI>
- POSIX `isatty`：<https://pubs.opengroup.org/onlinepubs/9799919799/functions/isatty.html>
- Windows VT 序列：<https://learn.microsoft.com/windows/console/console-virtual-terminal-sequences>
- NO_COLOR：<https://no-color.org/>
