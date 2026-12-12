# Ruby CLI 配色参考

> Ruby 标准库就能输出 ANSI 与检测 TTY；基础 Catppuccin 着色不需 gem。值对应官方 palette v1.8.0。

## 依赖选择

- 检查 `Gemfile`、`Gemfile.lock`、gemspec。若已有 `pastel`、`rainbow`、`tty-*` 等输出组件，优先复用项目现有包。
- 没有现成颜色库时，使用 Ruby 字符串与 `IO#tty?` 即可。若项目需要表格、交互提示等额外功能，先经提问工具确认是否引入相应 gem，不因基础着色自动增加依赖。

## 标准库示例

```ruby
PALETTE = {
  mocha: { green: [166, 227, 161] },
  latte: { green: [64, 160, 43] }
}.freeze # Catppuccin palette v1.8.0

def color_enabled?(io, mode: :auto, env: ENV)
  return false if env.fetch('NO_COLOR', '') != ''
  return false if env.fetch('TERM', '').downcase == 'dumb'
  return false if env.fetch('CLICOLOR', '') == '0'
  return false if mode == :never
  return true if mode == :always
  return true if %w[FORCE_COLOR CLICOLOR_FORCE].any? { |k| !env.fetch(k, '').empty? && env[k] != '0' }

  io.tty?
end

def write_success(message, theme: :mocha, mode: :auto, io: $stdout)
  rgb = PALETTE.fetch(theme).fetch(:green) # theme 需由参数解析器校验
  body = "OK #{message}"
  if color_enabled?(io, mode: mode)
    r, g, b = rgb
    io.write("\e[1;38;2;#{r};#{g};#{b}m#{body}\e[0m\n")
  else
    io.write("#{body}\n")
  end
end
```

stderr 要传入 `$stderr`，由该 IO 的 `tty?` 判断。命令行解析器先把 `--color` 转成 `:auto`、`:always` 或 `:never`。

## 注意事项

- `IO#tty?` 是 Ruby IO API，分别检查 `$stdout` / `$stderr`。
- `String#length` 不等同终端列宽。CJK、组合字符和 emoji 表格对齐需要已有宽度 gem；没有则询问用户或使用不对齐的简单输出。
- 始终保留 `OK`、`!`、`X`、`i` 等 ASCII 前缀。不要把不可信字符串用作格式模板、ANSI 颜色值或控制序列。
- 不发 OSC 改色/背景查询序列；非 TTY 与日志输出保持纯文本。

## 参考

- Ruby `IO#tty?`：<https://docs.ruby-lang.org/en/master/IO.html#method-i-tty-3F>
- Pastel：<https://github.com/peter-murach/pastel>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
