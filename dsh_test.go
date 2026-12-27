package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestIsSupportedNodeVersion(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		version   string
		supported bool
	}{
		// dsh 0.3.0 declares engines.node ^24.22.3 || >=26.13.1.
		{name: "minimum supported 24", version: "v24.22.3", supported: true},
		{name: "newer 24", version: "v24.24.0", supported: true},
		{name: "24 below the floor", version: "v24.22.2", supported: false},
		{name: "24.19 no longer enough", version: "v24.19.0", supported: false},
		{name: "24 below the floor (earlier)", version: "v24.9.0", supported: false},
		{name: "old 22 line", version: "v22.19.0", supported: false},
		{name: "unsupported 23", version: "v23.11.1", supported: false},
		{name: "25 is skipped", version: "v25.8.2", supported: false},
		{name: "26 below the floor", version: "v26.13.0", supported: false},
		{name: "minimum supported 26", version: "v26.13.1", supported: true},
		{name: "newer 26", version: "v26.15.1", supported: true},
		{name: "supported future major", version: "v27.0.0", supported: true},
		{name: "unsupported old major", version: "v20.20.0", supported: false},
		{name: "invalid version", version: "24.22.3", supported: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := isSupportedNodeVersion(tt.version); got != tt.supported {
				t.Fatalf("isSupportedNodeVersion(%q) = %v, want %v", tt.version, got, tt.supported)
			}
		})
	}
}

func TestFindCompatibleNodeInstallationSkipsOlderNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("test fixtures use POSIX executable scripts")
	}
	t.Parallel()

	oldDir := filepath.Join(t.TempDir(), "node-20", "bin")
	newDir := filepath.Join(t.TempDir(), "node-24", "bin")
	writeExecutable(t, filepath.Join(oldDir, "node"), "#!/bin/sh\necho v20.20.0\n")
	writeExecutable(t, filepath.Join(oldDir, "npm"), "#!/bin/sh\nexit 0\n")
	writeExecutable(t, filepath.Join(newDir, "node"), "#!/bin/sh\necho v24.22.3\n")
	writeExecutable(t, filepath.Join(newDir, "npm"), "#!/bin/sh\nexit 0\n")

	install, err := findCompatibleNodeInstallation([]string{oldDir, newDir})
	if err != nil {
		t.Fatalf("findCompatibleNodeInstallation() error = %v", err)
	}
	if install.nodePath != filepath.Join(newDir, "node") {
		t.Fatalf("nodePath = %q, want compatible runtime in %q", install.nodePath, newDir)
	}
	if install.npmPath != filepath.Join(newDir, "npm") {
		t.Fatalf("npmPath = %q, want npm beside selected Node", install.npmPath)
	}
	if install.version != "v24.22.3" {
		t.Fatalf("version = %q, want v24.22.3", install.version)
	}
}

func writeExecutable(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o755); err != nil {
		t.Fatal(err)
	}
}
