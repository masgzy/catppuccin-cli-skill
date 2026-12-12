# PowerShell CLI 配色参考

> 目标 PowerShell 7.2+；使用内置 `$PSStyle`，不加第三方依赖。PowerShell 7.2 起提供 `$PSStyle` 和 ANSI 输出支持。

## 规则

- 使用 `[Console]::Out` / `Error` 各自检测 `IsOutputRedirected` / `IsErrorRedirected`。
- 先执行 Skill 的统一优先级：非空 `NO_COLOR`、`TERM=dumb`、`CLICOLOR=0`、CLI never/always，再处理 FORCE 变量，最后检查目标流重定向状态。
- `$PSStyle.Foreground.FromRgb(r,g,b)` 生成 RGB ANSI；它不会自动实现本项目的全部开关顺序，应用层仍需裁决。
- 对控制台输出使用 ASCII 前缀；用户文字作为独立字符串值输出，不让其控制颜色选择。

## 示例

```powershell
function Test-CatppuccinColor {
    param([ValidateSet('stdout','stderr')] [string] $Stream = 'stdout',
          [ValidateSet('auto','always','never')] [string] $Mode = 'auto')

    if ($env:NO_COLOR) { return $false }
    if ($env:TERM -eq 'dumb') { return $false }
    if ($env:CLICOLOR -eq '0') { return $false }
    if ($Mode -eq 'never') { return $false }
    if ($Mode -eq 'always') { return $true }
    if (($env:FORCE_COLOR -and $env:FORCE_COLOR -ne '0') -or
        ($env:CLICOLOR_FORCE -and $env:CLICOLOR_FORCE -ne '0')) { return $true }

    if ($Stream -eq 'stderr') { return -not [Console]::IsErrorRedirected }
    return -not [Console]::IsOutputRedirected
}

function Write-CatppuccinSuccess {
    param([Parameter(Mandatory)] [string] $Message,
          [string] $Theme = 'mocha',
          [string] $Mode = 'auto')
    if ($Theme -eq 'latte') { $rgb = @(64, 160, 43) } else { $rgb = @(166, 227, 161) }
    if (Test-CatppuccinColor -Mode $Mode) {
        $style = $PSStyle.Foreground.FromRgb($rgb[0], $rgb[1], $rgb[2])
        Write-Output "$style`OK $Message$($PSStyle.Reset)"
    } else {
        Write-Output "OK $Message"
    }
}
```

## 注意事项

- PowerShell host 的 `$PSStyle.OutputRendering` 默认 `Host`，会按 host 行为处理管道/重定向中的 ANSI；如果程序有意传递原始 ANSI 文本，应明确设为 `ANSI` 并验证下游行为。
- PowerShell 5.1 没有 `$PSStyle`。需要兼容时应明确目标终端与 Windows VT 能力，或输出纯文本；不要假定 PS5.1 一定能渲染 24-bit ANSI。
- 以上 RGB 示例是 Catppuccin palette v1.8.0 的 `green`；扩展主题时为每个语义维护 Mocha/Latte 对照，且只允许经校验的主题值选择。
- 不发送 OSC 4/10/11/12 改色或查询序列。

## 参考

- Microsoft Learn：ANSI terminals / `$PSStyle`：<https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_ansi_terminals>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
