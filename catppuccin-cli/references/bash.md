# Bash / Zsh CLI 配色参考

> 适用 Bash 与 Zsh 脚本。零运行时第三方依赖；RGB 值对应 Catppuccin 官方 palette v1.8.0。示例使用 POSIX `printf` 格式，避免依赖 Bash 专属 `$'…'` 字符串。

## 依赖与策略

- Bash/Zsh 都可用 shell 内建的 `printf` 输出 ANSI；不为简单着色增加库。
- `NO_COLOR` 非空、`TERM=dumb`、`CLICOLOR=0` 和 `--color=never` 按 Skill 总规则优先处理，再考虑 `--color=always`、`FORCE_COLOR` / `CLICOLOR_FORCE`，最后检测实际输出 fd。
- stdout 与 stderr 分别检测。不要仅检查 stdout 后把颜色字符串转送到 stderr。
- 保留 `OK`、`!`、`X`、`i` 语义前缀。变量由 palette 选项产生，用户文本始终作为 `printf` 数据参数。

## 最小实现

```sh
# palette v1.8.0: Mocha green #a6e3a1; Latte green #40a02b
cp_mocha_green='166;227;161'
cp_latte_green='64;160;43'

cp_color_enabled() {
  stream_fd=$1
  color_mode=${2:-auto}
  [ -n "${NO_COLOR-}" ] && return 1
  [ "${TERM-}" = dumb ] && return 1
  [ "${CLICOLOR-}" = 0 ] && return 1
  case $color_mode in
    never) return 1 ;;
    always) return 0 ;;
  esac
  [ -n "${FORCE_COLOR-}" ] && [ "${FORCE_COLOR-}" != 0 ] && return 0
  [ -n "${CLICOLOR_FORCE-}" ] && [ "${CLICOLOR_FORCE-}" != 0 ] && return 0
  case $stream_fd in
    1) [ -t 1 ] ;;
    2) [ -t 2 ] ;;
    *) return 1 ;;
  esac
}

cp_success() {
  message=$1
  if cp_color_enabled 1 "${APP_COLOR_MODE:-auto}"; then
    printf '\033[1;38;2;%smOK %s\033[0m\n' "$cp_mocha_green" "$message"
  else
    printf 'OK %s\n' "$message"
  fi
}
```

脚本需让 Latte/Mocha 由经过校验的主题选项选择颜色变量。示例展示 stdout；stderr helper 应检测 fd 2 并写入 `>&2`。

## 注意事项

- 函数内变量在 Bash/Zsh 中可能污染调用者作用域；正式脚本可用 `local`，但 `local` 不属于 POSIX `sh`，本参考专用于 Bash/Zsh。共享代码另放 POSIX 版本 `references/sh.md`。
- 变量展开应双引号包围；禁止 `eval` 颜色参数、主题名或用户输入。
- 不输出 OSC 终端主题修改序列。非 TTY、日志和管道保持纯文本。
- Shell 字符串长度不是终端列宽；含 CJK 表格不要用 `${#value}` 估算宽度。

## 参考

- Bash ANSI-C quoting：<https://www.gnu.org/software/bash/manual/html_node/ANSI_002dC-Quoting.html>
- Zsh 条件表达式：<https://zsh.sourceforge.io/Doc/Release/Conditional-Expressions.html>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
