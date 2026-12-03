package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestUnselectedSubtitleColor(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	t.Setenv("NAP_CONFIG", configPath)
	t.Setenv("NAP_UNSELECTED_SUBTITLE_COLOR", "")
	if err := os.Unsetenv("NAP_UNSELECTED_SUBTITLE_COLOR"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NAP_BACKGROUND", "235")

	check := func(want lipgloss.Color) {
		t.Helper()
		styles := DefaultStyles(readConfig()).Snippets
		if got := styles.Focused.UnselectedSubtitle.GetForeground(); got != want {
			t.Errorf("focused unselected subtitle color = %v, want %v", got, want)
		}
		if got := styles.Blurred.UnselectedSubtitle.GetForeground(); got != lipgloss.Color("235") {
			t.Errorf("blurred unselected subtitle color = %v, want default background", got)
		}
	}

	check(lipgloss.Color("237"))
	if err := os.WriteFile(configPath, []byte("unselected_subtitle_color: '#a0a0a0'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	check(lipgloss.Color("#a0a0a0"))

	t.Setenv("NAP_UNSELECTED_SUBTITLE_COLOR", "250")
	check(lipgloss.Color("250"))
}
