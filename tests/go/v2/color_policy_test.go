package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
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

func newWriter(file *os.File, mode ColorMode) *colorprofile.Writer {
	w := colorprofile.NewWriter(file, os.Environ())
	switch mode {
	case ColorOff:
		w.Profile = colorprofile.NoTTY
	case ColorOn:
		w.Profile = colorprofile.TrueColor
	}
	return w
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

func TestColorPolicyAndV2Writer(t *testing.T) {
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
	styled := lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Bold(true).Render(message)

	var plain strings.Builder
	plainWriter := newWriter(os.Stdout, ColorOff)
	plainWriter.Forward = &plain
	if _, err := fmt.Fprint(plainWriter, styled); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(plain.String(), "\x1b") || plain.String() != message {
		t.Fatalf("NoTTY writer emitted ANSI or altered data: %q", plain.String())
	}

	var colored strings.Builder
	w := newWriter(os.Stdout, ColorOn)
	w.Forward = &colored
	if _, err := fmt.Fprint(w, styled); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(colored.String(), "\x1b[") || strings.Contains(colored.String(), "%!") {
		t.Fatalf("TrueColor writer output unexpected: %q", colored.String())
	}
}
