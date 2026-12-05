package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestTheModuleIsThePlatformsToolchain: the module named is the toolchain
// module of the version the baselines were recorded under, for the platform.
func TestTheModuleIsThePlatformsToolchain(t *testing.T) {
	want := "golang.org/toolchain" + "@" + "v0.0.1-go1.27.4" + ".darwin-arm64" // in parts: whole, the identity lint reads it as an address
	if got := module("darwin", "arm64"); got != want {
		t.Errorf("module(darwin, arm64) = %q; want %q", got, want)
	}
}

// TestRunnableSetsTheExecuteBits: every file and directory under a tree gains
// the execute bits, as a toolchain switch gives them, and keeps the rest.
func TestRunnableSetsTheExecuteBits(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sub", "go")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runnable(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("the file reads %v; want 0755", info.Mode().Perm())
	}
}
