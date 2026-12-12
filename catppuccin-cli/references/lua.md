# Lua CLI 配色参考

> Lua 标准库提供文件流与字符串输出，但没有可移植的 TTY 探测 API。基础 ANSI 输出不需额外库；自动模式下的 TTY 判断需要宿主提供回调，或使用项目已有的 POSIX 适配。

## 依赖选择

1. 先确认 Lua 版本与运行宿主（独立 `lua`、Neovim、游戏/应用宿主等），并检查已有模块。
2. 项目已有 `posix` / `luaposix` 或宿主 TTY API：复用它来判断实际输出流。
3. 没有 TTY API：通过提问工具询问是否增加适配依赖。用户选择不加时，`auto` 默认纯文本；只有用户显式选择 `--color=always` 且 `TERM` 不是 `dumb` 时才着色。
4. 不为基础 RGB 字符串拼接引入专门 ANSI 库。若现有项目已使用颜色模块，先核对其 `NO_COLOR`、force 和输出流行为。

## 可移植 helper

```lua
-- Catppuccin palette v1.8.0: Mocha green #a6e3a1; Latte green #40a02b
local palette = {
  mocha = { green = { 166, 227, 161 } },
  latte = { green = { 64, 160, 43 } },
}

local function color_enabled(is_tty, mode, env)
  mode = mode or "auto"
  env = env or {}
  if env.NO_COLOR and env.NO_COLOR ~= "" then return false end
  if string.lower(env.TERM or "") == "dumb" then return false end
  if env.CLICOLOR == "0" then return false end
  if mode == "never" then return false end
  if mode == "always" then return true end
  if (env.FORCE_COLOR and env.FORCE_COLOR ~= "" and env.FORCE_COLOR ~= "0") or
     (env.CLICOLOR_FORCE and env.CLICOLOR_FORCE ~= "" and env.CLICOLOR_FORCE ~= "0") then
    return true
  end
  return is_tty == true -- Lua 标准库不能自行检测 TTY
end

local function write_success(message, stream, is_tty, theme, mode, env)
  stream = stream or io.stdout
  theme = theme or "mocha"
  local rgb = assert(palette[theme], "unknown theme").green
  if color_enabled(is_tty, mode, env) then
    stream:write(string.format("\27[1;38;2;%d;%d;%dmOK %s\27[0m\n",
      rgb[1], rgb[2], rgb[3], message))
  else
    stream:write("OK " .. message .. "\n")
  end
end
```

将 `env` 显式传入便于在宿主中统一处理环境变量策略；不要让库私自覆盖 `NO_COLOR`。`message` 作为普通文本输出，不用作 `string.format` 格式模板。

## 注意事项

- `--color=auto|always|never` 和 `CLI_THEME=mocha|latte` 由宿主/参数解析器校验后传入。
- `io.stdout` / `io.stderr` 是 Lua 文件句柄，不保证有 `isatty()` 方法；不要虚构一个标准库 API。
- Lua 字符串长度按字节计算，不适合直接用于 CJK 表格宽度。
- 对于嵌入式 Lua，宿主可能重定向或过滤 ANSI；以宿主 API 为准。
- 状态前缀使用 ASCII；不写 OSC 终端主题序列。

## 参考

- Lua 5.4 Reference Manual：<https://www.lua.org/manual/5.4/manual.html#pdf-io>
- LuaPOSIX：<https://github.com/luaposix/luaposix>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
