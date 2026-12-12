package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

type ColorMode uint8

const (
	ColorAuto ColorMode = iota
	ColorOff
	ColorOn
)

// Mirrors resolveColorMode in references/go.md.
func resolveColorMode(colorArg string) ColorMode {
	if v, ok := os.LookupEnv("NO_COLOR"); ok && v != "" {
		return ColorOff
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return ColorOff
	}
	if os.Getenv("CLICOLOR") == "0" {
		return ColorOff
	}
	switch colorArg {
	case "never":
		return ColorOff
	case "always":
		return ColorOn
	case "", "auto":
	default:
		panic("colorArg must be validated as auto|never|always")
	}
	for _, key := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		if v, ok := os.LookupEnv(key); ok && v != "" && v != "0" {
			return ColorOn
		}
	}
	return ColorAuto
}

func renderer(file *os.File, mode ColorMode) *lipgloss.Renderer {
	r := lipgloss.NewRenderer(file)
	switch mode {
	case ColorOff:
		r.SetColorProfile(termenv.Ascii)
	case ColorOn:
		r.SetColorProfile(termenv.TrueColor)
	}
	return r
}

func clearColorEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for _, key := range []string{"NO_COLOR", "TERM", "CLICOLOR", "FORCE_COLOR", "CLICOLOR_FORCE"} {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestColorPolicyAndV1Renderer(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		arg  string
		want ColorMode
	}{
		{"NO_COLOR nonempty wins", map[string]string{"NO_COLOR": "0", "FORCE_COLOR": "1"}, "always", ColorOff},
		{"NO_COLOR empty ignored", map[string]string{"NO_COLOR": ""}, "auto", ColorAuto},
		{"TERM dumb wins", map[string]string{"TERM": "DUMB", "FORCE_COLOR": "1"}, "auto", ColorOff},
		{"CLICOLOR=0 wins", map[string]string{"CLICOLOR": "0"}, "always", ColorOff},
		{"never wins", map[string]string{"FORCE_COLOR": "1"}, "never", ColorOff},
		{"always", nil, "always", ColorOn},
		{"force", map[string]string{"FORCE_COLOR": "1"}, "auto", ColorOn},
		{"zero force ignored", map[string]string{"FORCE_COLOR": "0"}, "auto", ColorAuto},
		{"CLICOLOR_FORCE", map[string]string{"CLICOLOR_FORCE": "true"}, "auto", ColorOn},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearColorEnv(t, tc.env)
			if got := resolveColorMode(tc.arg); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	clearColorEnv(t, nil)
	message := fmt.Sprintf("OK 100%% %s", "ready")
	off := renderer(os.Stdout, ColorOff).NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Bold(true).Render(message)
	if strings.Contains(off, "\x1b") || off != message {
		t.Fatalf("Off renderer emitted ANSI or altered data: %q", off)
	}
	on := renderer(os.Stdout, ColorOn).NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Bold(true).Render(message)
	if !strings.Contains(on, "\x1b[") || strings.Contains(on, "%!") {
		t.Fatalf("On renderer output unexpected: %q", on)
	}
}

func TestFormattedTextIsWrittenAsData(t *testing.T) {
	message := fmt.Sprintf("literal 100%%: %s", "done")
	var out strings.Builder
	if _, err := fmt.Fprint(&out, message); err != nil {
		t.Fatal(err)
	}
	if out.String() != message {
		t.Fatalf("got %q, want %q", out.String(), message)
	}
}
