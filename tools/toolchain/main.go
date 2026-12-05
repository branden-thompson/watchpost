// Command toolchain fetches the go the gates are proven on, as the module
// cache's toolchain module, and prints its root (0.19.6 D-134). gcprobe keys
// the standard library std/ only under that root and refuses any other go, a
// system go1.27.4 included (0.19.6 D-75, D-116), so `make race` needs it first
// on the path. A download leaves bin and pkg/tool without execute bits, which
// the go command sets only when it switches toolchains itself; they are set
// here as that switch does (0.19.6 A-92).
//
// Every workflow's toolchain step and `make toolchain` run this one command:
// the workflow puts "<root>/bin" on its PATH and GOROOT=<root> in its
// environment; a contributor exports what `make toolchain` prints.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// version is the gcprobe baselines' go, and setup-go's in every workflow.
const version = "go1.27.4"

func main() {
	root, err := fetch()
	if err != nil {
		fmt.Fprintln(os.Stderr, "toolchain:", err)
		os.Exit(1)
	}
	fmt.Println(root)
}

// module is the toolchain module for a platform.
func module(goos, goarch string) string {
	return "golang.org/toolchain@v0.0.1-" + version + "." + goos + "-" + goarch
}

// fetch downloads this platform's toolchain module, makes its programs
// runnable, and returns its root.
func fetch() (string, error) {
	mod := module(runtime.GOOS, runtime.GOARCH)
	if out, err := exec.Command("go", "mod", "download", mod).CombinedOutput(); err != nil {
		return "", fmt.Errorf("go mod download %s: %v: %s", mod, err, strings.TrimSpace(string(out)))
	}
	cache, err := exec.Command("go", "env", "GOMODCACHE").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOMODCACHE: %w", err)
	}
	root := filepath.Join(strings.TrimSpace(string(cache)), mod)
	for _, dir := range []string{"bin", filepath.Join("pkg", "tool")} { // the two trees of programs (P10-02)
		if err := runnable(filepath.Join(root, dir)); err != nil {
			return "", err
		}
	}
	return root, nil
}

// runnable gives every directory and file under dir the execute bits, as
// the go command does when it switches to a downloaded toolchain.
func runnable(dir string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error { // bounded by the tree (P10-02)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return os.Chmod(path, info.Mode().Perm()|0o111)
	})
}
