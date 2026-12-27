package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionPattern(t *testing.T) {
	valid := []string{"0.1.1-rc.2", "1.2.3", "0.1.0-rc.8", "2.0.0-beta.1", "0.1.1-rc"}
	invalid := []string{"", "v0.1.1", "0.1", "abc", "@deepseek-ai/dsh@0.1.1-rc.2", "0.1.1 rc.2", "0.1.1-rc.2 "}
	for _, v := range valid {
		if !dshVersionPattern.MatchString(v) {
			t.Errorf("expected %q to match version pattern", v)
		}
	}
	for _, v := range invalid {
		if dshVersionPattern.MatchString(v) {
			t.Errorf("expected %q NOT to match version pattern", v)
		}
	}
}

func TestPinnedDSHPackageUsesConfigOverride(t *testing.T) {
	dir := t.TempDir()
	oldPath := configPath
	oldStateDir := os.Getenv(stateDirEnv)
	t.Cleanup(func() {
		configPath = oldPath
		os.Setenv(stateDirEnv, oldStateDir)
	})
	os.Setenv(stateDirEnv, dir)
	configPath = filepath.Join(stateDir(), "config.json")

	// No config file -> compiled-in default.
	if got := pinnedDSHPackage(); got != dshPackage {
		t.Fatalf("expected default pin %q, got %q", dshPackage, got)
	}
	if want := strings.TrimPrefix(dshPackage, "@deepseek-ai/dsh@"); currentDSHVersion() != want {
		t.Fatalf("expected current version %q, got %q", want, currentDSHVersion())
	}
	if v := currentDSHVersion(); !dshVersionPattern.MatchString(v) {
		t.Fatalf("pinned version %q does not match the accepted version pattern", v)
	}

	// A newer config override wins.
	if err := saveDesktopConfig(desktopConfig{DSHVersion: "9.9.9"}); err != nil {
		t.Fatal(err)
	}
	if got := pinnedDSHPackage(); got != "@deepseek-ai/dsh@9.9.9" {
		t.Fatalf("expected override pin, got %q", got)
	}
	if got := currentDSHVersion(); got != "9.9.9" {
		t.Fatalf("expected current version 9.9.9, got %q", got)
	}

	// An override older than the compiled pin is a leftover from a previous
	// build and must not keep the app on an outdated runtime.
	if err := saveDesktopConfig(desktopConfig{DSHVersion: "0.1.0-rc.1"}); err != nil {
		t.Fatal(err)
	}
	if got := pinnedDSHPackage(); got != dshPackage {
		t.Fatalf("expected stale override to be ignored, got %q", got)
	}
	if got := currentDSHVersion(); got != compiledDSHVersion() {
		t.Fatalf("expected compiled version %q, got %q", compiledDSHVersion(), got)
	}

	// Malformed config -> falls back to default.
	if err := os.WriteFile(configPath, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := pinnedDSHPackage(); got != dshPackage {
		t.Fatalf("expected fallback to default pin after malformed config, got %q", got)
	}
}

func TestSetDSHVersionValidation(t *testing.T) {
	dir := t.TempDir()
	oldPath := configPath
	oldStateDir := os.Getenv(stateDirEnv)
	t.Cleanup(func() {
		configPath = oldPath
		os.Setenv(stateDirEnv, oldStateDir)
	})
	os.Setenv(stateDirEnv, dir)
	configPath = filepath.Join(stateDir(), "config.json")

	a := NewApp() // nil ctx: no events emitted
	t.Cleanup(a.dsh.stop)
	if err := a.SetDSHVersion("not-a-version"); err == nil {
		t.Fatal("expected error for invalid version")
	}
	if err := a.SetDSHVersion("0.0.1"); err == nil {
		t.Fatal("expected error for a version older than the compiled pin")
	}
	if err := a.SetDSHVersion("1.2.3"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	cfg := loadDesktopConfig()
	if cfg.DSHVersion != "1.2.3" {
		t.Fatalf("expected config to persist 1.2.3, got %q", cfg.DSHVersion)
	}
}
