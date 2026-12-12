# Node.js / TypeScript CLI 配色参考

> 使用 Node 标准库即可输出 Catppuccin RGB ANSI；不要求安装第三方包。示例可用于 JavaScript 和 TypeScript（后者需项目已有 Node 类型声明）。色值来自官方 palette v1.8.0。

## 依赖选择

1. 检查 `package.json` 与锁文件（npm / pnpm / yarn / bun）。
2. 已有 `chalk`、`picocolors` 等着色依赖：复用项目现有包和版本，查对应 API；不要再加第二套颜色库。
3. 没有合适依赖：使用提问工具询问“Node 标准库，不新增包”或“新增/采用某个着色包”。不替用户自行选择依赖。
4. Ink、Inquirer 等交互 UI 库只在需求涉及 TUI/提示交互时考虑；确认需要后再询问依赖选择。

## 标准库实现

```js
const palette = {
  mocha: { green: [166, 227, 161] },
  latte: { green: [64, 160, 43] },
}; // Catppuccin palette v1.8.0

function colorEnabled(stream, mode = 'auto', env = process.env) {
  if (env.NO_COLOR) return false;
  if ((env.TERM || '').toLowerCase() === 'dumb') return false;
  if (env.CLICOLOR === '0') return false;
  if (mode === 'never') return false;
  if (mode === 'always') return true;
  if ([env.FORCE_COLOR, env.CLICOLOR_FORCE].some(v => v && v !== '0')) return true;
  return stream.isTTY === true;
}

function writeSuccess(message, { theme = 'mocha', mode = 'auto', stream = process.stdout } = {}) {
  const rgb = palette[theme].green; // theme 必须先由参数解析器校验
  const body = `OK ${message}`;
  if (colorEnabled(stream, mode)) {
    const [r, g, b] = rgb;
    stream.write(`\x1b[1;38;2;${r};${g};${b}m${body}\x1b[0m\n`);
  } else {
    stream.write(`${body}\n`);
  }
}
```

stderr 输出时传入 `process.stderr`，据该流的 `isTTY` 判断，不复用 stdout 状态。命令行解析器负责把 `--color` 规范化成 `auto|always|never`。

## 注意事项

- Node TTY API 支持 `isTTY`、颜色深度等探测；环境变量策略仍要按 Skill 优先级自行裁决，避免运行库的 `FORCE_COLOR` 行为压过 `NO_COLOR` 或 `TERM=dumb`。
- JavaScript 字符串长度是 UTF-16 code unit 数，不是终端显示列宽；CJK/emoji 表格不要用 `.length` 计算列宽。
- `message` 只作为数据输出。若来源不可信且可能包含 ESC 控制字符，应按项目日志/终端输出规则清理控制字符。
- 依赖 Node 的应用不会因为用了标准库 ANSI 就自动变成单文件可执行程序；打包/分发另由项目选择的构建工具决定。

## 参考

- Node.js TTY API：<https://nodejs.org/api/tty.html>
- Node.js `process.stdout`：<https://nodejs.org/api/process.html#processstdout>
- Chalk：<https://github.com/chalk/chalk>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
