use std::env;
use std::io::IsTerminal;
use std::sync::atomic::{AtomicU8, Ordering};

use catppuccin::PALETTE;
use comfy_table::{Cell, Color, Table};
use owo_colors::{OwoColorize, Style};

#[derive(Clone, Copy, Debug, PartialEq, Eq)]
#[repr(u8)]
pub enum ColorMode {
    Auto = 0,
    Off = 1,
    On = 2,
}

static COLOR_MODE: AtomicU8 = AtomicU8::new(ColorMode::Auto as u8);

pub fn color_mode() -> ColorMode {
    match COLOR_MODE.load(Ordering::Relaxed) {
        1 => ColorMode::Off,
        2 => ColorMode::On,
        _ => ColorMode::Auto,
    }
}

#[derive(Clone, Copy)]
pub enum Stream {
    Stdout,
    Stderr,
}

impl Stream {
    fn is_terminal(self) -> bool {
        match self {
            Self::Stdout => std::io::stdout().is_terminal(),
            Self::Stderr => std::io::stderr().is_terminal(),
        }
    }
}

pub fn paint(text: &str, style: Style, stream: Stream) -> String {
    let enabled = match color_mode() {
        ColorMode::Off => false,
        ColorMode::On => true,
        ColorMode::Auto => stream.is_terminal(),
    };
    if enabled {
        text.style(style).to_string()
    } else {
        text.to_owned()
    }
}

pub fn init_color_policy(color_arg: Option<&str>) -> ColorMode {
    let env_value = |key: &str| env::var(key).ok();
    let mode = if env_value("NO_COLOR").is_some_and(|v| !v.is_empty()) {
        ColorMode::Off
    } else if env_value("TERM").is_some_and(|v| v.eq_ignore_ascii_case("dumb")) {
        ColorMode::Off
    } else if env_value("CLICOLOR").is_some_and(|v| v == "0") {
        ColorMode::Off
    } else if color_arg == Some("never") {
        ColorMode::Off
    } else if color_arg == Some("always") {
        ColorMode::On
    } else if env_value("FORCE_COLOR").is_some_and(|v| !v.is_empty() && v != "0")
        || env_value("CLICOLOR_FORCE").is_some_and(|v| !v.is_empty() && v != "0")
    {
        ColorMode::On
    } else {
        ColorMode::Auto
    };
    COLOR_MODE.store(mode as u8, Ordering::Relaxed);
    mode
}

pub fn print_success(message: &str) -> String {
    let rgb = PALETTE.mocha.colors.green.rgb;
    let style = Style::new().truecolor(rgb.r, rgb.g, rgb.b).bold();
    paint(&format!("OK {message}"), style, Stream::Stdout)
}

pub fn status_table() -> String {
    let rgb = PALETTE.mocha.colors.mauve.rgb;
    let mut table = Table::new();
    table.set_header(vec![Cell::new("Name").fg(Color::Rgb {
        r: rgb.r,
        g: rgb.g,
        b: rgb.b,
    })]);
    match color_mode() {
        ColorMode::Off => {
            table.force_no_tty();
        }
        ColorMode::On => {
            table.enforce_styling();
        }
        ColorMode::Auto => {}
    }
    table.to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    const ENV_KEYS: &[&str] = &["NO_COLOR", "TERM", "CLICOLOR", "FORCE_COLOR", "CLICOLOR_FORCE"];

    fn with_env(values: &[(&str, &str)], check: impl FnOnce()) {
        let saved: Vec<_> = ENV_KEYS.iter().map(|key| (*key, env::var(*key).ok())).collect();
        for key in ENV_KEYS {
            env::remove_var(key);
        }
        for (key, value) in values {
            env::set_var(key, value);
        }
        check();
        for (key, value) in saved {
            if let Some(value) = value {
                env::set_var(key, value);
            } else {
                env::remove_var(key);
            }
        }
    }

    #[test]
    fn priority_matrix_and_zero_ansi_output() {
        let cases: &[(&[(&str, &str)], Option<&str>, ColorMode)] = &[
            (&[("NO_COLOR", "0"), ("FORCE_COLOR", "1")], Some("always"), ColorMode::Off),
            (&[("NO_COLOR", "")], None, ColorMode::Auto),
            (&[("TERM", "DUMB"), ("FORCE_COLOR", "1")], None, ColorMode::Off),
            (&[("CLICOLOR", "0")], Some("always"), ColorMode::Off),
            (&[("FORCE_COLOR", "1")], Some("never"), ColorMode::Off),
            (&[], Some("always"), ColorMode::On),
            (&[("FORCE_COLOR", "1")], Some("auto"), ColorMode::On),
            (&[("FORCE_COLOR", "0")], Some("auto"), ColorMode::Auto),
            (&[("CLICOLOR_FORCE", "true")], Some("auto"), ColorMode::On),
        ];
        for (envs, arg, expected) in cases {
            with_env(envs, || assert_eq!(init_color_policy(*arg), *expected));
        }

        COLOR_MODE.store(ColorMode::Off as u8, Ordering::Relaxed);
        let plain = print_success("100% ready");
        assert_eq!(plain, "OK 100% ready");
        assert!(!plain.contains('\x1b'));
        assert!(!status_table().contains('\x1b'));

        COLOR_MODE.store(ColorMode::On as u8, Ordering::Relaxed);
        assert!(print_success("ready").contains('\x1b'));
        assert!(status_table().contains('\x1b'));
        COLOR_MODE.store(ColorMode::Auto as u8, Ordering::Relaxed);
    }
}
