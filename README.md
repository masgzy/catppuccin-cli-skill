# Catppuccin CLI 配色 Skill

[![GitHub release](https://img.shields.io/github/v/release/masgzy/catppuccin-cli-skill?display_name=tag&style=flat-square)](https://github.com/masgzy/catppuccin-cli-skill/releases/latest)
[![License: CC BY 4.0](https://img.shields.io/badge/License-CC%20BY%204.0-lightgrey.svg?style=flat-square)](https://creativecommons.org/licenses/by/4.0/)
[![GitHub stars](https://img.shields.io/github/stars/masgzy/catppuccin-cli-skill?style=flat-square)](https://github.com/masgzy/catppuccin-cli-skill/stargazers)
[![GitHub issues](https://img.shields.io/github/issues/masgzy/catppuccin-cli-skill?style=flat-square)](https://github.com/masgzy/catppuccin-cli-skill/issues)

面向编码助手的 Catppuccin CLI 配色 Skill，提供 Python、Go、Rust、Shell、PowerShell、C/C++、Perl、Ruby、Node.js/TypeScript、Lua 的终端配色规范与示例，涵盖语义色、TTY、`NO_COLOR`、动态文本和依赖选择。

## 下载

[![下载最新版本 ZIP](https://img.shields.io/badge/下载-最新版本%20ZIP-8839ef?style=for-the-badge&logo=github)](https://github.com/masgzy/catppuccin-cli-skill/releases/latest/download/catppuccin-cli-skill.zip)

也可以前往 [Releases](https://github.com/masgzy/catppuccin-cli-skill/releases) 查看版本说明和文件校验值。

## 支持语言

| 语言 | 参考文档 | 主要实现选择 |
|---|---|---|
| Python | [`references/python.md`](catppuccin-cli/references/python.md) | 项目已有 Rich 时复用；没有时先询问是否走标准库或增加依赖 |
| Go | [`references/go.md`](catppuccin-cli/references/go.md) | `lipgloss`；需区分 v1 与 v2 的输出行为 |
| Rust | [`references/rust.md`](catppuccin-cli/references/rust.md) | 官方 `catppuccin` crate 与 `owo-colors` |
| POSIX Shell | [`references/sh.md`](catppuccin-cli/references/sh.md) | POSIX 内建命令，无运行时第三方依赖 |
| Bash / Zsh | [`references/bash.md`](catppuccin-cli/references/bash.md) | 内建 `printf` 与 TTY 测试 |
| PowerShell | [`references/powershell.md`](catppuccin-cli/references/powershell.md) | PowerShell 7.2+ `$PSStyle` |
| C | [`references/c.md`](catppuccin-cli/references/c.md) | C 标准库与平台 TTY API |
| C++ | [`references/cpp.md`](catppuccin-cli/references/cpp.md) | 标准库与平台 TTY API；可选 fmt / FTXUI |
| Perl | [`references/perl.md`](catppuccin-cli/references/perl.md) | Perl 标准库；可复用核心 `Term::ANSIColor` |
| Ruby | [`references/ruby.md`](catppuccin-cli/references/ruby.md) | 标准库 IO 与 ANSI；已有 gem 时复用 |
| Node.js / TypeScript | [`references/node.md`](catppuccin-cli/references/node.md) | Node TTY API；已有着色包时复用 |
| Lua | [`references/lua.md`](catppuccin-cli/references/lua.md) | ANSI 基础输出；TTY 由宿主/适配模块提供 |

## 安装

下载 ZIP 并解压，将其中的 `catppuccin-cli/` 目录复制到编码助手的 Skill 目录。保留 `SKILL.md` 和 `references/` 的相对位置。

常见项目级目录示例：

- Claude Code：`.claude/skills/catppuccin-cli/`
- Codex：`.agents/skills/catppuccin-cli/`

个人级安装目录因助手和配置而异；将 Skill 文件夹放进该助手扫描的 `skills/` 目录即可。安装后重新载入项目或开启新对话，让助手识别 Skill。

## 使用

在支持 `SKILL.md` 格式的编码助手中直接描述任务，例如：

> 给这个 Python CLI 的成功、警告和错误消息加入 Catppuccin 配色，兼容 `NO_COLOR`、管道输出和 Mocha/Latte 切换；先检查是否已有 `rich`，若没有，先问我选择标准库还是新增 Rich 依赖。

也可以指定其他语言：

> 参考 Go 文档，为命令行表格增加 Mocha/Latte 语义配色，并确认 lipgloss 主版本对应的输出方式。

Skill 会按语言选择对应的 `references/<language>.md`。它提供实现规范与参考示例，不是可直接链接到应用中的配色库。

## 设计约定

- 提供 Mocha（深色）与 Latte（浅色）主题。
- 按 `title`、`success`、`warn`、`error`、`info` 等语义组织颜色。
- 正确处理 `NO_COLOR`、`TERM=dumb`、TTY、命令行颜色选项和强制颜色变量。
- 保留 ASCII 状态前缀，确保无色输出仍清晰。
- 动态文本作为数据传递，不拼入富文本 markup 或 ANSI 控制序列。
- 未提供官方语言 palette 包时，以 Catppuccin 官方 palette 数据为来源，并注明版本。

Python、Ruby、Node.js/TypeScript 等运行时依赖会增加项目环境和部署维护成本。本 Skill 优先复用项目已有依赖；没有时，通过提问工具让用户决定标准库实现或新增包，不默认替用户引入依赖。

## 更新日志

变更按版本、日期和 `Added` / `Changed` / `Fixed` 等类别整理，详见 [CHANGELOG.md](CHANGELOG.md)。发布页面的 Release notes 与对应版本条目保持一致。

## 贡献

欢迎提交 Issue 和 Pull Request。新增语言参考时，请说明使用的 palette 来源、第三方依赖及其版本，并覆盖无色输出、非 TTY、`TERM=dumb`、CJK 显示宽度和动态文本处理。

## 许可

本项目的 Skill 指令和文档采用 [Creative Commons Attribution 4.0 International（CC BY 4.0）](LICENSE)。再利用或改编时，请保留作者署名、许可链接，并说明是否作过修改。

Catppuccin 名称和调色板属于上游项目。色值取自 [Catppuccin 官方 palette](https://github.com/catppuccin/palette)，参考 palette v1.8.0（提交 [`07d02aa`](https://github.com/catppuccin/palette/commit/07d02aa110ef9eb7e7427afca5c73ba9cf7f8ebd)）；上游仓库标注为 MIT License，本项目在 `catppuccin-cli/LICENSES/Catppuccin-MIT.txt` 附上对应许可副本。本项目与 Catppuccin 官方组织无隶属或背书关系。上游素材仍受其各自许可约束。

---

<p align="center">由社区维护 · 中文文档</p>
