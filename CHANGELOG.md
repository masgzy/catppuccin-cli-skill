# 更新日志

所有值得关注的变更均按版本倒序记录。格式参考 [Keep a Changelog 1.1.0](https://keepachangelog.com/zh-CN/1.1.0/)，版本遵循[语义化版本](https://semver.org/lang/zh-CN/)。

## [Unreleased]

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

[Unreleased]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.2.0...HEAD
[1.2.0]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/masgzy/catppuccin-cli-skill/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/masgzy/catppuccin-cli-skill/releases/tag/v1.0.0
