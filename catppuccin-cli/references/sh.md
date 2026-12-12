# POSIX Shell CLI 配色（Catppuccin）

> 适用范围：POSIX `sh`（dash、ash、bash 的 POSIX 模式）。调色板值来自 Catppuccin 官方 `palette.json` v1.8.0；Shell 没有可移植的官方运行时 palette 包，本方案不增加依赖。

## 1. 约定

- 默认 Mocha；用 `CLI_THEME=mocha|latte` 显式选择。Shell 无法可靠探测终端背景，不发送 OSC 查询。
- 语义名对应官方 palette 色名：`title=mauve`、`success=green`、`warn=peach`、`error=red`、`muted=subtext0`、`path=blue`、`number=yellow`、`info=sky`、`keyword=pink`、`link=lavender`。
- 保留 `OK`、`!`、`X`、`i` 等 ASCII 前缀；颜色关闭时意义完整。
- 优先级统一为：非空 `NO_COLOR` → `TERM=dumb` → `CLICOLOR=0` → `--color=never` → `--color=always` → `FORCE_COLOR` / `CLICOLOR_FORCE` → 对目标输出流做 TTY 探测。
- ANSI 只由程序写入文本，不改终端调色板；不使用 OSC 4/10/11/12。

## 2. 最小实现

调用方先解析参数，将 `--color=auto|always|never` 结果设为 `APP_COLOR_MODE`（默认 `auto`）。不要在样式函数里 `eval` 用户输入。

```sh
# ui.sh — POSIX sh；色值同 Catppuccin 官方 palette.json v1.8.0。
: "${CLI_THEME:=mocha}"
: "${APP_COLOR_MODE:=auto}"

case $CLI_THEME in
  latte) _cp_mauve='136;57;239'; _cp_green='64;160;43'; _cp_peach='254;100;11'; _cp_red='210;15;57'; _cp_subtext0='108;111;133'; _cp_blue='30;102;245'; _cp_yellow='223;142;29'; _cp_sky='4;165;229'; _cp_pink='234;118;203'; _cp_lavender='114;135;253' ;;
  *)     _cp_mauve='203;166;247'; _cp_green='166;227;161'; _cp_peach='250;179;135'; _cp_red='243;139;168'; _cp_subtext0='166;173;200'; _cp_blue='137;180;250'; _cp_yellow='249;226;175'; _cp_sky='137;220;235'; _cp_pink='245;194;231'; _cp_lavender='180;190;254' ;;
esac

# $1 为 1 时启用 ANSI。可通过重定向函数的 stdout 分别判断目标流。
_cp_color_enabled() {
  [ "${NO_COLOR-}" ] && return 1
  [ "${TERM-}" = dumb ] && return 1
  [ "${CLICOLOR-}" = 0 ] && return 1
  case ${APP_COLOR_MODE-auto} in
    never) return 1 ;;
    always) return 0 ;;
  esac
  [ "${FORCE_COLOR-}" ] && [ "${FORCE_COLOR-}" != 0 ] && return 0
  [ "${CLICOLOR_FORCE-}" ] && [ "${CLICOLOR_FORCE-}" != 0 ] && return 0
  [ -t 1 ]
}

# message 作为 printf 的数据参数，不得拼进格式串。
_cp_print() {
  color=$1; prefix=$2; message=$3
  if _cp_color_enabled; then
    printf '\033[1;38;2;%sm%s %s\033[0m\n' "$color" "$prefix" "$message"
  else
    printf '%s %s\n' "$prefix" "$message"
  fi
}
cp_success() { _cp_print "$_cp_green" 'OK' "$1"; }
cp_warn()   { _cp_print "$_cp_peach" '!' "$1"; }
cp_error()  { _cp_print "$_cp_red" 'X' "$1" >&2; }
cp_info()   { _cp_print "$_cp_sky" 'i' "$1"; }
```

示例：

```sh
. ./ui.sh
cp_success "已读取 $filename"
cp_error '无法打开配置文件'
```

## 3. 审计要点

- 每个输出流分别判定 TTY：`cp_error` 对整个函数调用做 `>&2` 重定向，因此函数内部的 `_cp_color_enabled` 执行 `[ -t 1 ]` 时，fd 1 已指向 stderr；它会检查实际目标流。若改成在函数内部只重定向 `printf`，TTY 检查则应同步改为检查 stderr（例如单独定义 stderr 入口并使用 `[ -t 2 ]`）。
- 颜色参数和值域应由程序常量决定。不要把任意环境变量原样插入 CSI 序列，也不要用 `eval`。
- `NO_COLOR` 仅在存在且非空时启用；`NO_COLOR=0` 仍是非空，按约定禁色；`NO_COLOR=` 不禁色。
- `FORCE_COLOR` / `CLICOLOR_FORCE` 只接受非空且不等于 `0`；`TERM=dumb` 和关闭项永远优先。
- shell 函数的变量默认是全局的，函数内部变量名应加私有前缀；并发子进程彼此隔离，但同一 shell 的陷阱/回调需留意覆盖。
- 不输出彩色日志到文件。进度条只在目标 fd 是 TTY 时使用 `\r` 重绘；其余场景输出稀疏的换行摘要。
- POSIX `sh` 的字符串长度不是终端列宽；表格含 CJK 时用固定宽布局或纯文本，不用 `${#text}` 做显示宽度。

## 4. 依赖

运行时零第三方依赖。只使用 `printf`、`test` 与 POSIX shell。若项目已有 `tput`，它可用于能力查询，但不能代替 `NO_COLOR`、`TERM=dumb` 和命令行开关的优先级裁决。

## 5. 参考

- 官方 palette JSON：<https://github.com/catppuccin/palette/blob/main/palette.json>
- Catppuccin 官方色板：<https://catppuccin.com/palette/>
- NO_COLOR：<https://no-color.org/>
