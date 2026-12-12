# Perl CLI 配色参考

> 目标 Perl 5 CLI；优先使用核心模块与标准输出文件句柄，不要求安装额外 CPAN 模块。palette 值对应 Catppuccin v1.8.0。

## 实现选择

- Perl 的 `-t STDOUT` / `-t STDERR` 可检测各自输出是否连接终端。
- 核心模块 `Term::ANSIColor` 提供命名 ANSI 颜色和 RGB true-color 语法，但各 Perl 版本自带的模块版本不同。项目已经使用它时可复用；未使用时，基础着色直接用 `printf` 输出 RGB ANSI，避免仅为几条消息增加模块。
- 若需要选择是否新增 CPAN 依赖，先检查 `cpanfile`、`Makefile.PL`、`Build.PL` 与锁定依赖；未安装 `Term::ANSIColor` 且项目确需其 API 时，通过提问工具征求选择。
- 对 `Term::ANSIColor` 行为需特别核对：其 `NO_COLOR` 处理基于变量是否设置，空值也会禁色，与本 Skill 的“存在且非空”规则不同；不要让模块默认行为代替应用优先级。

## 标准库 helper

```perl
use strict;
use warnings;

# 官方 palette v1.8.0：Mocha green #a6e3a1，Latte green #40a02b
my %green = (
    mocha => [166, 227, 161],
    latte => [64, 160, 43],
);

sub color_enabled {
    my ($fh, $mode) = @_;
    $mode //= 'auto';
    return 0 if defined($ENV{NO_COLOR}) && length($ENV{NO_COLOR});
    return 0 if ($ENV{TERM} // '') eq 'dumb';
    return 0 if ($ENV{CLICOLOR} // '') eq '0';
    return 0 if $mode eq 'never';
    return 1 if $mode eq 'always';
    return 1 if grep { defined($_) && length($_) && $_ ne '0' }
                    @ENV{qw(FORCE_COLOR CLICOLOR_FORCE)};
    return -t $fh ? 1 : 0;
}

sub print_success {
    my ($fh, $message, $theme, $mode) = @_;
    $theme //= 'mocha';
    my $rgb = $green{$theme} // $green{mocha};
    if (color_enabled($fh, $mode)) {
        printf {$fh} "\e[1;38;2;%d;%d;%dmOK %s\e[0m\n", @$rgb, $message;
    } else {
        printf {$fh} "OK %s\n", $message;
    }
}
```

调用时把 `STDOUT` 或 `STDERR` 作为 `$fh` 传入，使 TTY 判断与写入目标一致。解析器应校验 `--color` 和主题枚举；不能把用户输入放进 ANSI 序列或格式串。

## 注意事项

- `printf {$fh} FORMAT, DATA` 可避免把动态文本当格式模板。
- Term::ANSIColor 的 `colored()` 能安全包裹普通内容，但检查所用版本的 `NO_COLOR` 与 CLICOLOR 行为；若启用其环境变量开关，须在模块初始化/首次常量使用前设置。
- Perl 里的字符串长度不是终端列宽；CJK 表格对齐需已有宽度模块，若未有则先问用户是否接受依赖，或采用简单逐行输出。
- 颜色关闭后保留 `OK`、`!`、`X`、`i` 等前缀；日志文件不包含 ANSI。

## 参考

- Perl core `Term::ANSIColor`：<https://perldoc.perl.org/Term::ANSIColor>
- Perl `-t` 文件测试运算符：<https://perldoc.perl.org/functions/-X>
- NO_COLOR：<https://no-color.org/>
- Catppuccin palette：<https://github.com/catppuccin/palette/blob/main/palette.json>
