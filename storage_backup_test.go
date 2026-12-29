package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeStorageUnit(t *testing.T, home, name, body string) string {
	t.Helper()
	p := filepath.Join(home, "storages", name+".json")
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBackupLegacyStoragesCopiesV2Units(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DSH_HOME", home)
	writeStorageUnit(t, home, "workspace", `{"unit":{"name":"workspace","version":2},"tables":{}}`)
	writeStorageUnit(t, home, "schedule", `{"unit":{"name":"schedule","version":2},"tables":{}}`)

	var logs []string
	backupLegacyStorages(func(format string, args ...any) { logs = append(logs, fmt.Sprintf(format, args...)) })

	for _, name := range []string{"workspace", "schedule"} {
		src, err := os.ReadFile(filepath.Join(home, "storages", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		dst, err := os.ReadFile(filepath.Join(home, "backups", "pre-0.4.0", name+".json"))
		if err != nil {
			t.Fatalf("backup for %s: %v", name, err)
		}
		if string(dst) != string(src) {
			t.Fatalf("backup for %s = %q, want %q", name, dst, src)
		}
	}
	if len(logs) != 2 {
		t.Fatalf("logged %d backup lines, want 2: %v", len(logs), logs)
	}
	for _, line := range logs {
		if !strings.Contains(line, "pre-0.4.0") {
			t.Fatalf("backup log line %q does not name the backup directory", line)
		}
	}
}

func TestBackupLegacyStoragesSkipsMigratedAndMissingUnits(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DSH_HOME", home)
	writeStorageUnit(t, home, "workspace", `{"unit":{"name":"workspace","version":3},"tables":{}}`)

	var logs []string
	backupLegacyStorages(func(format string, args ...any) { logs = append(logs, fmt.Sprintf(format, args...)) })

	if _, err := os.Stat(filepath.Join(home, "backups", "pre-0.4.0", "workspace.json")); !os.IsNotExist(err) {
		t.Fatalf("v3 workspace must not be backed up (stat err = %v)", err)
	}
	if len(logs) != 0 {
		t.Fatalf("expected no logs for migrated/missing units, got %v", logs)
	}
}

func TestBackupLegacyStoragesKeepsFirstBackup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DSH_HOME", home)
	original := `{"unit":{"name":"workspace","version":2},"tables":{"workspaces":{"a":1}}}`
	writeStorageUnit(t, home, "workspace", original)

	backupLegacyStorages(nil)
	// Simulate a later run where the source changed but the first backup exists.
	writeStorageUnit(t, home, "workspace", `{"unit":{"name":"workspace","version":2},"tables":{"changed":true}}`)
	backupLegacyStorages(nil)

	got, err := os.ReadFile(filepath.Join(home, "backups", "pre-0.4.0", "workspace.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Fatalf("backup was overwritten: got %q, want %q", got, original)
	}
}

func TestBackupLegacyStoragesIgnoresUnreadableUnit(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DSH_HOME", home)
	writeStorageUnit(t, home, "workspace", "not-json")

	backupLegacyStorages(nil)
	if _, err := os.Stat(filepath.Join(home, "backups", "pre-0.4.0", "workspace.json")); !os.IsNotExist(err) {
		t.Fatalf("unparseable storage must not be backed up (stat err = %v)", err)
	}
}
