package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUserSettingsSharesHookRulesDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("GREPPLE_SETTINGS", path)
	shared := t.TempDir()
	content := fmt.Sprintf(`{"anchors":{},"hooks":{"rules_dir":%q}}`, shared)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	settings, err := LoadConfig("", true)
	if err != nil || settings.User.RulesDirectory() != shared {
		t.Fatalf("loaded rules dir: %q, %v", settings.User.RulesDirectory(), err)
	}
}

func TestUserSettingsWithoutHooksStaysReadableByOlderBinaries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("GREPPLE_SETTINGS", path)
	settings, err := LoadConfig("", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.SaveUserSettings(settings.User); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(written), `"hooks"`) {
		t.Fatalf("unset hooks written to settings: %s", written)
	}
}

func TestUserSettingsRejectsRelativeSharedRulesOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("GREPPLE_SETTINGS", path)
	settings, err := LoadConfig("", true)
	if err != nil {
		t.Fatal(err)
	}
	err = settings.SaveUserSettings(UserSettings{Hooks: &Hooks{RulesDir: "rules"}})
	if err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Fatalf("relative rules dir saved: %v", err)
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Fatal("invalid settings were written")
	}
}

func TestUserSettingsFileRemainsPrivateAndStrict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	t.Setenv("GREPPLE_SETTINGS", path)
	settings, err := LoadConfig("", true)
	if err != nil {
		t.Fatal(err)
	}
	if err := settings.SaveUserSettings(UserSettings{Anchors: Anchors{DefaultProvider: "native"}}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("settings permissions: %v, %v", info, err)
	}
	loaded, err := LoadConfig("", true)
	if err != nil || loaded.User.Anchors.DefaultProvider != "native" {
		t.Fatalf("loaded settings: %+v, %v", loaded, err)
	}
	if err := os.WriteFile(path, []byte(`{"anchors":{},"token":"not-a-user-setting"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadConfig("", true); err == nil {
		t.Fatal("user settings accepted a credential field")
	}
}
