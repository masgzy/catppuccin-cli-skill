# v1.2.1 审计与验证记录

审计基线：main 的 92ad212。输入为用户提供的 x86 Agent ZIP，SHA-256：
`c37b42dc3ee008a3919eb4c187670e82d910606fcee75df3775b67208915b2bb`。

原报告称已运行 Rust/Go/Rich 的完整依赖与 PTY 矩阵，但输入 ZIP 不含相应测试工程、锁文件或执行日志。本次将其作为来源报告，不能把那些通过数当成本机重新验证的结果。本机实际为 Linux ARM64；下列检查与源文件修改由本次复审独立完成。

## 修复内容

- Rust 各输出示例使用 `init_color_policy` / `paint`，禁色时不构造带样式文本；stdout/stderr 分别判断。纠正“supports-color 自动转换 truecolor 为 256/16 色”的错误说法：当前参考只决定是否着色，不实现颜色深度降级。全局 override 不是 paint 的组成部分。
- Go 增加通用 `resolveColorMode`，区分 v1 每流 renderer 与 v2 每流 writer；禁色分别使用 Ascii / NoTTY。修复已渲染文本再被当 `fmt.Fprintf` 格式串解析的问题；进度条逐流判断重绘，并修正 Markdown 代码块边界。
- Python Rich 的关闭路径使用 `color_system=None`，移除 bold 等样式。Console 显式绑定实际输出流，Auto 经公开 `force_terminal=stream.isatty()` 决定，避免 `FORCE_COLOR=0`、空值及 `TTY_COMPATIBLE` 再覆盖应用策略；不使用私有 `_environ` 初始化参数。
- Skill 最小模板提示先初始化颜色策略；保留“已有 Rich 则复用，没有时先问用户”的依赖规则。清理未经核实的生态版本排名。
- 限定 Go 双主版本依赖冲突结论：Agent 报告的特定组合失败，不代表 Go 模块机制禁止 v1/v2 共存。
- 更新 CHANGELOG，保留中文 README 和许可原文。

## 可复跑检查

仓库 `tests/verify_examples.py` 从当前 Markdown 提取实际函数，检查 Python 策略、Rich 输出、真实 PTY、Rust 优先级和 Shell/Perl/Node 语法。使用 `python3 tests/verify_examples.py`；Rust 策略矩阵使用 `rustc --test tests/rust_policy.rs -o /tmp/catppuccin-policy-test && /tmp/catppuccin-policy-test`。Rust 测试仅覆盖标准库策略函数，不代表 crate API 编译成功；Rich 缺少时该部分明确跳过，可先在隔离环境安装 `rich==15.0.0`。运行结果以脚本输出为准。

本轮最终独立执行结果：Python 标准库策略 14 组通过；Rich 15.0.0 的 stdout/stderr 策略 28 组通过，另有 2 组真实 PTY 检查通过；Rust 1.75 标准库测试 1 个（含 9 组策略场景）通过；Bash、POSIX sh、Perl、Node 示例语法检查通过；Markdown 顶层代码块闭合检查通过；Git diff 空白检查通过。

## 构建限制与工具链

- 按用户要求卸载 apt Go，安装官方 g 1.8.0，并由 g 安装 Go 1.27.5 linux/arm64。g 归档和 Go 归档均经各自官方 SHA-256 校验。临时本机镜像解决 Go runtime DNS 的容器路径问题，安装后停止。
- Go 版本命令成功，但编译子进程遇到 `fork/exec .../compile: permission denied`，随后临时目录映射又出现 GOROOT / preprofile 不可见；本轮未完成 Go 第三方依赖编译或 PTY 矩阵，不能宣称它们通过。未修改系统挂载、SELinux 或 Android 权限。
- apt Rust/Cargo 为 1.75。实际 cargo 检查指出 owo-colors 4.4.0 要求 rustc 1.83+；comfy-table 8.0.1 为 Edition 2024、要求 Rust 1.88+。本轮未完成整套 crate 编译，未改低依赖 edition 或 MSRV。Rust 标准库测试可运行且通过。
- lipgloss v2.1.1 要求 Go 1.26+，colorprofile v0.4.3 要求 Go 1.25+；文档补充这些工具链要求。
- 未在 Windows、tmux、SSH 或其它真实目标终端上实测；其余语言没有完成全量运行验证。

## GitHub Actions 参考验证夹具

本次在 `.github/workflows/reference-validation.yml` 增加 Ubuntu x86_64 jobs，分别验证 Python/Rich 与 shell 示例、Rust 目标依赖 API，以及 Go lipgloss v1/v2 两个独立模块。测试工程只用于编译和测试参考代码片段/API，**不属于 Skill，也不会在 Skill 使用时运行**。README 明确说明该边界，并记录本地 Agent 环境受 MSRV/子进程执行限制，故需要在 Actions 编译。

只有 workflow 在 GitHub 上实际执行后才能报告 CI 通过；本机 yaml/格式/策略静态检查不替代远端 Actions 结果。

## 归档与提交

最终 ZIP 以本地 Git 提交树导出，包含提交中的文档与测试；逐成员比对 Git blob，并做 ZIP CRC 检查。最终 SHA-256 在交付回复中给出，不在 ZIP 内记录其自身摘要。此轮创建本地 commit，不创建远端 Release。

## 关键源码依据

- Rich 15.0.0：https://github.com/Textualize/rich/blob/v15.0.0/rich/console.py
- colorprofile 0.4.3 writer：https://github.com/charmbracelet/colorprofile/blob/v0.4.3/writer.go
- colorprofile 0.4.3 环境策略：https://github.com/charmbracelet/colorprofile/blob/v0.4.3/env.go
- termenv 0.16.0：https://github.com/muesli/termenv/blob/v0.16.0/termenv.go
- lipgloss v1 renderer：https://github.com/charmbracelet/lipgloss/blob/v1.1.0/renderer.go
- lipgloss v2 writer：https://github.com/charmbracelet/lipgloss/blob/v2.1.1/writer.go
- comfy-table 8.0.1：https://docs.rs/crate/comfy-table/8.0.1/source/Cargo.toml
