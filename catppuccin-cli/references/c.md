# C CLI 配色（Catppuccin）

> 目标：C11 CLI；核心样式不依赖第三方库。调色板取值对应 Catppuccin 官方 `palette.json` v1.8.0。POSIX 与 Windows 的 TTY/ANSI 初始化需分别处理。

## 1. 设计

- 保持 Mocha/Latte 双口味，使用 `APP_THEME=mocha|latte` 或应用参数切换。不要假定可探测终端背景。
- 统一语义映射：title/mauve、success/green、warn/peach、error/red、path/blue、number/yellow、info/sky、keyword/pink、muted/subtext0、link/lavender。
- 颜色优先级：非空 `NO_COLOR` > `TERM=dumb` > `CLICOLOR=0` > `--color=never` > `--color=always` > `FORCE_COLOR`/`CLICOLOR_FORCE` > 目标流 TTY 自动探测。硬关闭优先于强制开启。
- 用户内容只作为 `%s` 参数传给 `printf`/`fprintf`；不拼接格式串，不把用户输入放进 ANSI 参数。
- 始终有 `OK`、`!`、`X`、`i` ASCII 前缀。

## 2. ANSI 与 TTY helper

下面示例在 POSIX 使用 `isatty(fileno(stream))`；Windows 可用 `_isatty(_fileno(stream))`。编译时在 Windows 头文件中包含 `<io.h>`，POSIX 包含 `<unistd.h>`。

```c
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#ifdef _WIN32
#  include <io.h>
#  define isatty _isatty
#  define fileno _fileno
#else
#  include <unistd.h>
#endif

typedef enum { COLOR_AUTO, COLOR_ALWAYS, COLOR_NEVER } color_mode;
typedef struct { unsigned char r, g, b; } rgb;

/* 调用处完成 CLI 参数解析，并传入所选模式与实际目标流。 */
static int color_enabled(FILE *stream, color_mode mode) {
    const char *v;
    v = getenv("NO_COLOR");
    if (v && *v) return 0;
    v = getenv("TERM");
    if (v && strcmp(v, "dumb") == 0) return 0;
    v = getenv("CLICOLOR");
    if (v && strcmp(v, "0") == 0) return 0;
    if (mode == COLOR_NEVER) return 0;
    if (mode == COLOR_ALWAYS) return 1;
    v = getenv("FORCE_COLOR");
    if (v && *v && strcmp(v, "0") != 0) return 1;
    v = getenv("CLICOLOR_FORCE");
    if (v && *v && strcmp(v, "0") != 0) return 1;
    return isatty(fileno(stream)) != 0;
}

static void print_status(FILE *out, const char *prefix, rgb c,
                         const char *message, color_mode mode) {
    if (color_enabled(out, mode))
        fprintf(out, "\033[1;38;2;%u;%u;%um%s %s\033[0m\n",
                c.r, c.g, c.b, prefix, message);
    else
        fprintf(out, "%s %s\n", prefix, message);
}

/* 官方 palette.json v1.8.0 中 Mocha green = #a6e3a1 */
static const rgb mocha_green = {166, 227, 161};
```

在程序参数解析阶段处理 `--color=auto|always|never`，然后传相应 `color_mode`。主题选择处为各语义创建两套 RGB 常量，Mocha/Latte 值按官方 JSON 录入，并在常量旁保留来源版本注释。

## 3. Windows 注意事项

Windows 控制台需通过 `GetConsoleMode` / `SetConsoleMode` 为目标控制台句柄启用 `ENABLE_VIRTUAL_TERMINAL_PROCESSING`，并在写入前保留、恢复原 mode。失败时关闭颜色。对重定向文件不要尝试启用 VT；TTY 探测使用 `_isatty`。MinGW/MSYS、Windows Terminal 与旧版 conhost 的行为不同，分别验证。

## 4. 依赖与边界

- 仅使用 C 标准库与平台 TTY API；无必需第三方库。
- `isatty` 不属于 ISO C，需平台适配层。跨平台工程也可选 C 库（如 `libuv`）；`p-ranav/indicators` 是 C++ 库，适用于 C++ 项目，不是 C 依赖。无论选用哪种库，都应核对其 `NO_COLOR`、dumb terminal、强制颜色和输出流策略，不能直接依赖未经确认的默认值。
- C 标准库没有 Unicode 列宽 API。CJK 表格应采用固定列宽、外部宽度库（如 `utf8proc`/`wcwidth`）或不用表格；`strlen` 统计字节，不能用于显示宽度。
- 不发送 OSC 改色或查询序列；不输出 ANSI 到日志文件。

## 5. 参考

- Catppuccin palette JSON：<https://github.com/catppuccin/palette/blob/main/palette.json>
- POSIX `isatty`：<https://pubs.opengroup.org/onlinepubs/9799919799/functions/isatty.html>
- Windows Console Virtual Terminal Sequences：<https://learn.microsoft.com/windows/console/console-virtual-terminal-sequences>
- NO_COLOR：<https://no-color.org/>
