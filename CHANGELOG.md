# 更新日志

所有值得关注的变更均按版本倒序记录。格式参考 [Keep a Changelog 1.1.0](https://keepachangelog.com/zh-CN/1.1.0/)，版本遵循[语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

## [1.2.1] - 2026-12-12

### Fixed

- Rust 参考文档：输出函数、多行渲染、边框、进度条、链接等示例按统一优先级链显式裁决（`init_color_policy` + `paint`），禁色时输出零 ANSI 纯文本；stdout/stderr 按实际写入流分别判断；表格自行执行禁色策略并删除 comfy-table 8.x 已移除的 `print_stdout()` 用法。
- Go 参考文档：区分 lipgloss v1 renderer 与 v2 writer 输出路径，记录 termenv v0.16.0 / colorprofile v0.4.3 的环境变量差异，补逐流输出及 writer 路由示例。
- Python 参考文档：Rich 15.0.0 使用 `color_system=None` 实现禁色零 ANSI；补环境变量行为说明、依赖规则并移除旧的未实现假设。
- Go 示例统一通过 `resolveColorMode()` 配置逐流 renderer/writer；修复已渲染文本再次当 `fmt.Fprintf` 格式串、进度/表格 renderer 可能错配 stdout/stderr 的问题。
- Python Rich 15 的 auto 路径将 `FORCE_COLOR` 空值与 `"0"` 视为未强制，通过公开的 `force_terminal=stream.isatty()` 按实际输出流恢复探测。
- Rust 文档说明 `set_override` 不属于 `paint()` 路径，也不保证自定义样式自动禁色。
- Rust 参考文档补上 owo-colors 4.4.0 / comfy-table 8.0.1 的 Rust MSRV，并澄清 paint 不做 TrueColor/256/16 色深度降级。
- Go 参考文档注明 lipgloss v2 / colorprofile 最低 Go 版本；将特定 lipgloss 依赖组合冲突限定为 Agent 报告的具体组合，不再写成模块机制禁止共存。
- 缩小 Rust/Go 可运行性和验证措辞，清楚分开来源报告与本机验证。

### Changed

- 增加针对声明依赖版本的行为核查记录；Agent 提供的测试结果与本机独立复核范围分开标注。
- 发布包新增 `REVISION-NOTES-v1.2.1.md`，记录修改内容、验证来源与未执行项。
- Rust 参考实现使用显式颜色分支与 `std::io::IsTerminal`，将 `supports-colors` feature 标为仅替代条件 API 时需要。
- 新增独立 Rust、Go v1/v2 编译/行为测试与 GitHub Actions x86_64 Linux 工作流；测试夹具不作为 Skill 运行时组件。
- README 增加 CI tests 的范围说明：验证参考示例与依赖 API，不测试 Skill 的本地运行时。

## [1.2.0] - 2026-12-12

### Added

- Bash/Zsh、PowerShell、Perl、Ruby、Node.js/TypeScript 和 Lua 的配色参考文档。
- 各新增语言的 TTY、颜色优先级、依赖选择和平台注意事项。
- 为 PowerShell `$PSStyle`、Node TTY、Ruby IO、Perl `Term::ANSIColor`、Bash ANSI quoting 和 Lua 标准 IO 补充官方文档链接。

### Changed

- Skill 语言路由扩展至 12 类语言/运行环境。
- 统一运行时依赖策略：先检查现有依赖，优先复用；缺少时尽可能通过提问工具征求用户选择。
- README 语言矩阵与依赖说明同步扩展。

## [1.1.0] - 2026-12-12

### Added

- Python 依赖决策流程：检查项目依赖清单，已有 Rich 时直接复用。
- 项目没有 Rich 时，通过用户提问工具在标准库实现与新增 Rich 依赖之间征求选择。
- Python 标准库 ANSI 着色示例，支持 Mocha/Latte RGB、TTY、`NO_COLOR`、`TERM=dumb` 与颜色开关优先级。

### Changed

- Python 参考将 Rich 改为条件依赖，不再默认要求安装 `rich`。
- `catppuccin` Python palette 包单独视为可选依赖；未采用该包时使用带 palette 版本和色名注释的常量。
- 更新 README 的 Python 使用示例和依赖说明。

## [1.0.1] - 2026-12-12

### Fixed

- 修正 Rust `owo-colors` 条件着色与 `TERM=dumb` 说明。
- 修正 Go lipgloss v2 writer 旁路和全局环境变量修改说明。
- 收敛 Python 对未附实现、包元数据和第三方库行为的未验证表述。

## [1.0.0] - 2026-12-12

### Added

- 发布中文 Catppuccin CLI 配色 Skill，覆盖 Python、Go、Rust、POSIX Shell、C 和 C++。
- 增加 Shields 徽章、安装/使用说明、CC BY 4.0 项目许可和上游 palette 归属说明。
- 在 GitHub Release 附上可直接安装的 Skill ZIP。

[Unreleased]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.2.1...HEAD
[1.2.1]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/masgzy/catppuccin-cli-skill/releases/tag/v1.0.0
