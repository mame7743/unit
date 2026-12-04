package test

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestCLIBinary は cmd/unit を実際にビルドして起動する結合テスト。
// 引数処理の詳細は internal/cli のテストで確認する。
func TestCLIBinary(t *testing.T) {
	name := "unit"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-o", bin, "github.com/mame7743/unit/cmd/unit")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"1", "km", "m"}, "1000 m\n"},
		{[]string{"--si", "210", "GPa"}, "2.1e+11 Pa\n"},
		{[]string{"--quantity", "Pa*s"}, "dynamic viscosity (Pa*s)\n"},
		{[]string{"--constant", "g0"}, "9.80665 m/s^2\n"},
	}
	for _, c := range cases {
		out, err := exec.Command(bin, c.args...).Output()
		if err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if string(out) != c.stdout {
			t.Fatalf("%v: stdout = %q, want %q", c.args, out, c.stdout)
		}
	}

	err := exec.Command(bin, "1", "m", "s").Run()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() == 0 {
		t.Fatalf("dimension mismatch: err = %v, want non-zero exit", err)
	}

	out, err := exec.Command(bin, "--help").Output()
	if err != nil {
		t.Fatalf("--help: %v", err)
	}
	if !strings.Contains(string(out), "usage:") {
		t.Fatalf("--help output = %q, want usage", out)
	}
}
