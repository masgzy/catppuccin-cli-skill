"""Run documented output-policy checks. Rich is optional; install rich==15.0.0 to test it."""
import contextlib
import importlib.metadata
import io
import os
from pathlib import Path
import re
import select
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[1]
REFS = ROOT / "catppuccin-cli/references"
CASES = [
    ({}, "auto", True, True), ({}, "auto", False, False),
    ({"NO_COLOR": ""}, "auto", True, True),
    ({"NO_COLOR": "0", "FORCE_COLOR": "1"}, "always", True, False),
    ({"TERM": "dumb", "FORCE_COLOR": "1"}, "always", True, False),
    ({"CLICOLOR": "0", "CLICOLOR_FORCE": "1"}, "always", True, False),
    ({"FORCE_COLOR": "1"}, "never", True, False),
    ({}, "always", False, True), ({"FORCE_COLOR": "1"}, "auto", False, True),
    ({"FORCE_COLOR": "0"}, "auto", False, False),
    ({"FORCE_COLOR": "0"}, "auto", True, True),
    ({"FORCE_COLOR": ""}, "auto", False, False),
    ({"FORCE_COLOR": ""}, "auto", True, True),
    ({"TTY_COMPATIBLE": "1"}, "auto", False, False),
]

@contextlib.contextmanager
def environment(values):
    original = os.environ.copy()
    try:
        os.environ.clear()
        os.environ.update(values)
        yield
    finally:
        os.environ.clear()
        os.environ.update(original)

class Stream(io.StringIO):
    def __init__(self, tty):
        super().__init__()
        self.tty = tty
    def isatty(self):
        return self.tty

md = (REFS / "python.md").read_text()
stdlib = re.search(r"### 标准库实现片段.*?```python\n(.*?)\n```", md, re.S).group(1)
ns = {}
exec(compile(stdlib, "python.md:stdlib", "exec"), ns)
for env, mode, tty, expected in CASES:
    with environment(env):
        assert ns["color_enabled"](Stream(tty), mode) == expected, (env, mode, tty)
print(f"PASS Python standard-library policy: {len(CASES)} cases")

try:
    from rich.console import Console
    from rich.style import Style
    from rich.text import Text
except ImportError:
    print("SKIP Rich: install rich==15.0.0 in an isolated environment")
else:
    version = importlib.metadata.version("rich")
    assert version == "15.0.0", f"Expected Rich 15.0.0, got {version}"
    helper = re.search(r"```python\n(import os\nimport sys\nfrom rich.console import Console\n.*?)(?=\nconsole\s*=)", md, re.S).group(1)
    rich_ns = {}
    exec(compile(helper, "python.md:rich", "exec"), rich_ns)
    make = rich_ns["_make_console"]
    for env, mode, tty, expected in CASES:
        for stderr in (False, True):
            out = Stream(tty)
            with environment(env), contextlib.redirect_stdout(out), contextlib.redirect_stderr(out):
                make(stderr=stderr, color_mode=mode).print(Text("OK 50% [literal]", style=Style(color="#a6e3a1", bold=True)))
            result = out.getvalue()
            assert ("\x1b" in result) == expected, (env, mode, tty, stderr, repr(result))
            assert "50% [literal]" in result
    print(f"PASS Rich {version}: {len(CASES) * 2} stream/policy cases")
    if os.name == "posix":
        import pty
        for value in ("", "0"):
            master, slave = pty.openpty()
            try:
                with os.fdopen(slave, "w", buffering=1) as stream:
                    with environment({"TERM": "xterm-256color", "FORCE_COLOR": value}), contextlib.redirect_stdout(stream):
                        console = make()
                        assert console.is_terminal
                        console.print(Text("OK PTY", style=Style(color="#a6e3a1", bold=True)))
                    assert select.select([master], [], [], 2)[0], "No PTY output"
                    assert b"\x1b" in os.read(master, 4096)
            finally:
                os.close(master)
        print("PASS Rich: 2 real PTY cases")

for file, lang, command, suffix in [
    ("sh.md", "sh", ["sh", "-n"], ".sh"),
    ("bash.md", "sh", ["bash", "-n"], ".sh"),
    ("perl.md", "perl", ["perl", "-c"], ".pl"),
    ("node.md", "js", ["node", "--check"], ".js"),
]:
    if not shutil.which(command[0]):
        print(f"SKIP {file}: {command[0]} unavailable")
        continue
    code = re.search(rf"```{lang}\n(.*?)\n```", (REFS / file).read_text(), re.S).group(1)
    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory) / ("example" + suffix)
        path.write_text(code)
        subprocess.run(command + [str(path)], check=True, capture_output=True)
    print(f"PASS {file}: syntax only")

for path in (ROOT / "catppuccin-cli").rglob("*.md"):
    opened = False
    for line in path.read_text().splitlines():
        if re.match(r"^ {0,3}```", line):
            opened = not opened
    assert not opened, f"Unclosed code fence: {path}"
print("PASS Markdown top-level code fences")
