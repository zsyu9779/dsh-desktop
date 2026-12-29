package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testNodeInstall mirrors a plausible nodeInstallation for buildCommand, which
// never executes the child so the paths only need to be non-empty.
func testNodeInstall() nodeInstallation {
	return nodeInstallation{nodePath: "/usr/local/bin/node", npmPath: "/usr/local/bin/npm", version: "24.22.3"}
}

func TestBuildCommandExposesDSHWorkspace(t *testing.T) {
	ws := t.TempDir()
	t.Setenv("DSH_WORKSPACE", ws)

	m := &dshManager{}
	cmd, err := m.buildCommand(context.Background(), 12345, testNodeInstall())
	if err != nil {
		t.Fatalf("buildCommand: %v", err)
	}

	if cmd.Dir != ws {
		t.Fatalf("cmd.Dir = %q, want %q", cmd.Dir, ws)
	}

	found := false
	for _, kv := range cmd.Env {
		if kv == "DSH_WORKSPACE="+ws {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("DSH_WORKSPACE=%s not present in child env", ws)
	}
}

func TestBuildCommandDefaultWorkspaceIsHome(t *testing.T) {
	t.Setenv("DSH_WORKSPACE", "")
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home dir")
	}

	m := &dshManager{}
	cmd, err := m.buildCommand(context.Background(), 12345, testNodeInstall())
	if err != nil {
		t.Fatalf("buildCommand: %v", err)
	}

	for _, kv := range cmd.Env {
		if kv == "DSH_WORKSPACE="+home {
			return
		}
	}
	t.Fatalf("DSH_WORKSPACE=%s (home default) not present in child env", home)
}

func envValue(env []string, key string) (string, bool) {
	prefix := key + "="
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			return strings.TrimPrefix(kv, prefix), true
		}
	}
	return "", false
}

// dsh 0.4.0 turns product telemetry on by default for the web profile. The
// shell pins the previous (0.3.x) default of telemetry disabled.
func TestBuildCommandDisablesTelemetryByDefault(t *testing.T) {
	t.Setenv("DSH_TELEMETRY_MODE", "")
	t.Setenv("DSH_TELEMETRY_DISABLED", "")

	m := &dshManager{}
	cmd, err := m.buildCommand(context.Background(), 12345, testNodeInstall())
	if err != nil {
		t.Fatalf("buildCommand: %v", err)
	}
	if got, _ := envValue(cmd.Env, "DSH_TELEMETRY_MODE"); got != "DISABLED" {
		t.Fatalf("DSH_TELEMETRY_MODE = %q, want DISABLED", got)
	}
}

func TestBuildCommandRespectsExplicitTelemetryChoice(t *testing.T) {
	t.Setenv("DSH_TELEMETRY_MODE", "FEEDBACK")
	t.Setenv("DSH_TELEMETRY_DISABLED", "")

	m := &dshManager{}
	cmd, err := m.buildCommand(context.Background(), 12345, testNodeInstall())
	if err != nil {
		t.Fatalf("buildCommand: %v", err)
	}
	if got, _ := envValue(cmd.Env, "DSH_TELEMETRY_MODE"); got != "FEEDBACK" {
		t.Fatalf("DSH_TELEMETRY_MODE = %q, want FEEDBACK", got)
	}

	t.Setenv("DSH_TELEMETRY_MODE", "")
	t.Setenv("DSH_TELEMETRY_DISABLED", "1")
	cmd, err = m.buildCommand(context.Background(), 12345, testNodeInstall())
	if err != nil {
		t.Fatalf("buildCommand: %v", err)
	}
	if got, ok := envValue(cmd.Env, "DSH_TELEMETRY_DISABLED"); !ok || got != "1" {
		t.Fatalf("DSH_TELEMETRY_DISABLED = %q (present=%v), want 1", got, ok)
	}
}

func TestTelemetryEnvOnlyDefaultsWhenUnset(t *testing.T) {
	env := telemetryEnv([]string{"PATH=/bin", "DSH_TELEMETRY_MODE="})
	if got, _ := envValue(env, "DSH_TELEMETRY_MODE"); got != "DISABLED" {
		t.Fatalf("empty mode should default to DISABLED, got %q", got)
	}
	for _, value := range []string{"PRODUCT", "FEEDBACK,PRODUCT", "DISABLED"} {
		env = telemetryEnv([]string{"DSH_TELEMETRY_MODE=" + value})
		if got, _ := envValue(env, "DSH_TELEMETRY_MODE"); got != value {
			t.Fatalf("explicit mode %q was rewritten to %q", value, got)
		}
	}
	env = telemetryEnv([]string{"DSH_TELEMETRY_DISABLED=0"})
	if _, ok := envValue(env, "DSH_TELEMETRY_MODE"); ok {
		t.Fatalf("DSH_TELEMETRY_DISABLED should suppress the default mode, env=%v", env)
	}
}

func TestFindCachedDSHExecutableRequiresPinnedCompleteDlx(t *testing.T) {
	root := t.TempDir()
	packageDir := filepath.Join(root, "cache-key", "install-key", "node_modules", "@deepseek-ai", "dsh")
	if err := os.MkdirAll(packageDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "package.json"), []byte(`{"version":"0.1.1-rc.2"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "cache-key", "install-key", "node_modules", ".bin", "dsh")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if got := findCachedDSHExecutable([]string{root}, "0.1.1-rc.2"); got != bin {
		t.Fatalf("findCachedDSHExecutable() = %q, want %q", got, bin)
	}
	if got := findCachedDSHExecutable([]string{root}, "9.9.9"); got != "" {
		t.Fatal(fmt.Sprintf("wrong version returned %q", got))
	}
}
