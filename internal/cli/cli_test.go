package cli_test

import (
	"math"
	"strings"
	"testing"

	"github.com/mame7743/unit"
	"github.com/mame7743/unit/internal/cli"
)

func approx(t *testing.T, want, got float64) {
	t.Helper()
	if want == got {
		return
	}
	if want == 0 {
		if got != 0 {
			t.Fatalf("want 0, got %v", got)
		}
		return
	}
	if rel := math.Abs(got-want) / math.Abs(want); rel > 1e-12 {
		t.Fatalf("want %v, got %v (relative error %v)", want, got, rel)
	}
}

type cliResult struct {
	stdout string
	stderr string
	code   int
}

func runCLI(t *testing.T, args ...string) cliResult {
	t.Helper()
	var stdout, stderr strings.Builder
	code := cli.Run(args, &stdout, &stderr)
	return cliResult{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

// cliValue は出力 "<value> <unit>" の数値部分を検証し、値を返す。
func cliValue(t *testing.T, r cliResult, wantUnit string) float64 {
	t.Helper()
	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
	}
	if r.stderr != "" {
		t.Fatalf("stderr = %q, want empty", r.stderr)
	}
	out := strings.TrimSuffix(r.stdout, "\n")
	value, unitSymbol, ok := strings.Cut(out, " ")
	if !ok {
		t.Fatalf("stdout = %q, want \"<value> <unit>\"", r.stdout)
	}
	if unitSymbol != wantUnit {
		t.Fatalf("unit = %q, want %q", unitSymbol, wantUnit)
	}
	v, err := unit.ParseValue(value)
	if err != nil {
		t.Fatalf("stdout value %q is not a number: %v", value, err)
	}
	return v
}

func TestCLIConvert(t *testing.T) {
	t.Run("L01 simple", func(t *testing.T) {
		r := runCLI(t, "1", "km", "m")
		if got := strings.TrimSuffix(r.stdout, "\n"); got != "1000 m" {
			t.Fatalf("stdout = %q, want %q", got, "1000 m")
		}
		if r.code != 0 || r.stderr != "" {
			t.Fatalf("exit=%d stderr=%q, want 0 and empty", r.code, r.stderr)
		}
	})

	t.Run("L02 negative exponent value", func(t *testing.T) {
		approx(t, -2.5, cliValue(t, runCLI(t, "-2.5e-3", "m", "mm"), "mm"))
	})

	t.Run("L03 compound unit", func(t *testing.T) {
		approx(t, 1, cliValue(t, runCLI(t, "1", "N/mm^2", "MPa"), "MPa"))
	})

	t.Run("L08 scientific and grouped input", func(t *testing.T) {
		approx(t, 1000, cliValue(t, runCLI(t, "1.0E6", "mm", "m"), "m"))
		approx(t, 1e6, cliValue(t, runCLI(t, "1,000", "km", "m"), "m"))
	})

	t.Run("M11 material data", func(t *testing.T) {
		approx(t, 7.85e-9, cliValue(t, runCLI(t, "7,850", "kg/m^3", "t/mm^3"), "t/mm^3"))
		approx(t, 210000, cliValue(t, runCLI(t, "2.1E2", "GPa", "N/mm^2"), "N/mm^2"))
	})

	t.Run("M19 temperature and ratio", func(t *testing.T) {
		approx(t, 293.15, cliValue(t, runCLI(t, "20", "°C", "K"), "K"))
		approx(t, 0.05, cliValue(t, runCLI(t, "500", "ppm", "%"), "%"))
	})
}

func TestCLIErrors(t *testing.T) {
	cases := map[string][]string{
		"L04 invalid number":   {"nope", "m", "cm"},
		"L04 trailing digits":  {"1abc", "m", "cm"},
		"L04 NaN":              {"NaN", "m", "cm"},
		"L05 unknown unit":     {"1", "foo", "m"},
		"L05 dimension":        {"1", "m", "s"},
		"L06 missing operand":  {"1", "m"},
		"L06 extra operand":    {"1", "m", "cm", "extra"},
		"L09 bad grouping":     {"1,00", "mm", "m"},
		"L09 missing exponent": {"1E+", "mm", "m"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, args...)
			if r.code == 0 {
				t.Fatalf("exit code = 0, want non-zero (stdout: %q)", r.stdout)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q, want empty", r.stdout)
			}
			if strings.TrimSpace(r.stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}

	t.Run("L05 messages differ", func(t *testing.T) {
		unknown := runCLI(t, "1", "foo", "m")
		mismatch := runCLI(t, "1", "m", "s")
		if !strings.Contains(unknown.stderr, "foo") {
			t.Fatalf("unknown-unit stderr = %q, want it to mention foo", unknown.stderr)
		}
		if !strings.Contains(mismatch.stderr, "dimension") {
			t.Fatalf("dimension stderr = %q, want it to mention a dimension mismatch", mismatch.stderr)
		}
	})

	t.Run("L06 usage", func(t *testing.T) {
		r := runCLI(t, "1", "m")
		if !strings.Contains(r.stderr, "usage") {
			t.Fatalf("stderr = %q, want usage", r.stderr)
		}
	})
}

func TestCLIExactOutput(t *testing.T) {
	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"1", "km", "m"}, "1000 m\n"},
		{[]string{"-40", "°C", "K"}, "233.15 K\n"},
		{[]string{"0", "°C", "K"}, "273.15 K\n"},
		{[]string{"273.15", "K", "°C"}, "0 °C\n"},
		{[]string{"500", "ppm", "%"}, "0.05 %\n"},
		{[]string{"210", "GPa", "N/mm^2"}, "210000 N/mm^2\n"},
		{[]string{"7,850", "kg/m^3", "t/mm^3"}, "7.85e-9 t/mm^3\n"},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
			}
			if r.stderr != "" {
				t.Fatalf("stderr = %q, want empty", r.stderr)
			}
			if r.stdout != c.stdout {
				t.Fatalf("stdout = %q, want %q", r.stdout, c.stdout)
			}
		})
	}
}

func TestCLIHelp(t *testing.T) {
	r := runCLI(t, "--help")
	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0", r.code)
	}
	if r.stderr != "" {
		t.Fatalf("stderr = %q, want empty", r.stderr)
	}
	if !strings.Contains(r.stdout, "usage") {
		t.Fatalf("stdout = %q, want usage", r.stdout)
	}
	if !strings.Contains(r.stdout, "unit 1 km m") {
		t.Fatalf("stdout = %q, want a conversion example", r.stdout)
	}
}

func TestCLISITargets(t *testing.T) {
	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"--si", "210", "GPa"}, "2.1e+11 Pa\n"},
		{[]string{"--si-base", "1", "N"}, "1 kg*m/s^2\n"},
		{[]string{"--si-base", "7.85", "g/cm^3"}, "7850 kg/m^3\n"},
		{[]string{"--si", "0", "°C"}, "273.15 K\n"},
		{[]string{"--si", "500", "ppm"}, "0.0005 1\n"},
		{[]string{"--si", "-40", "°C"}, "233.15 K\n"},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
			}
			if r.stderr != "" {
				t.Fatalf("stderr = %q, want empty", r.stderr)
			}
			if r.stdout != c.stdout {
				t.Fatalf("stdout = %q, want %q", r.stdout, c.stdout)
			}
		})
	}
}

func TestCLISITargetErrors(t *testing.T) {
	cases := map[string][]string{
		"L15 extra target":      {"--si", "1", "m", "cm"},
		"L15 base extra target": {"--si-base", "1", "m", "cm"},
		"L16 unknown flag":      {"--foo", "1", "m"},
		"dimension free target": {"--si", "1", "foo"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, args...)
			if r.code == 0 {
				t.Fatalf("exit code = 0, want non-zero (stdout: %q)", r.stdout)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q, want empty", r.stdout)
			}
			if strings.TrimSpace(r.stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}
}

func TestCLIQuantity(t *testing.T) {
	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"--quantity", "GPa"}, "pressure (Pa)\n"},
		{[]string{"--quantity", "Pa*s"}, "dynamic viscosity (Pa*s)\n"},
		{[]string{"--quantity", "m/s"}, "velocity (m/s)\n"},
		{[]string{"--quantity", "1/K"}, "thermal expansion coefficient (1/K)\n"},
		{[]string{"--quantity", "kg/(m*s^2)"}, "pressure (Pa)\n"},
		{[]string{"--quantity", "kg/s"}, "mass flow rate (kg/s)\n"},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
			}
			if r.stdout != c.stdout {
				t.Fatalf("stdout = %q, want %q", r.stdout, c.stdout)
			}
		})
	}
}

func TestCLIQuantityErrors(t *testing.T) {
	cases := map[string][]string{
		"L20 unknown quantity": {"--quantity", "m^5"},
		"L21 extra argument":   {"--quantity", "m", "cm"},
		"invalid unit":         {"--quantity", "foo"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, args...)
			if r.code == 0 {
				t.Fatalf("exit code = 0, want non-zero (stdout: %q)", r.stdout)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q, want empty", r.stdout)
			}
			if strings.TrimSpace(r.stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}
}

func TestCLIConstant(t *testing.T) {
	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"--constant", "g0"}, "9.80665 m/s^2\n"},
		{[]string{"--constant", "g0", "mm/s^2"}, "9806.65 mm/s^2\n"},
		{[]string{"--constant", "c", "km/s"}, "299792.458 km/s\n"},
		{[]string{"--constant", "atm", "kPa"}, "101.325 kPa\n"},
		{[]string{"--constant", "standard gravity"}, "9.80665 m/s^2\n"},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
			}
			if r.stdout != c.stdout {
				t.Fatalf("stdout = %q, want %q", r.stdout, c.stdout)
			}
		})
	}
}

func TestCLIConstantsList(t *testing.T) {
	r := runCLI(t, "--constants")
	if r.code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
	}
	for _, want := range []string{"g0", "standard gravity", "9.80665 m/s^2"} {
		if !strings.Contains(r.stdout, want) {
			t.Fatalf("stdout = %q, want it to contain %q", r.stdout, want)
		}
	}
}

func TestCLIConstantErrors(t *testing.T) {
	cases := map[string][]string{
		"L28 unknown constant": {"--constant", "nope"},
		"L28 dimension":        {"--constant", "g0", "Pa"},
		"L29 extra argument":   {"--constants", "g0"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, args...)
			if r.code == 0 {
				t.Fatalf("exit code = 0, want non-zero (stdout: %q)", r.stdout)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q, want empty", r.stdout)
			}
			if strings.TrimSpace(r.stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}
}

func TestCLICombinedValueUnit(t *testing.T) {
	cases := []struct {
		args   []string
		stdout string
	}{
		{[]string{"1.32MPa"}, "1.32 MPa\n"},
		{[]string{"1,000K"}, "1000 K\n"},
		{[]string{"-2.5e-3mm"}, "-0.0025 mm\n"},
		{[]string{"210GPa"}, "210 GPa\n"},
		{[]string{"2.5mm^2"}, "2.5 mm^2\n"},
		{[]string{"1000"}, "1000 1\n"},
		{[]string{"--si", "1.32MPa"}, "1.32e+6 Pa\n"},
		{[]string{"--si", "210GPa"}, "2.1e+11 Pa\n"},
		{[]string{"--si-base", "1,000K"}, "1000 K\n"},
		{[]string{"--quantity", "210GPa"}, "pressure (Pa)\n"},
	}
	for _, c := range cases {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			r := runCLI(t, c.args...)
			if r.code != 0 {
				t.Fatalf("exit code = %d, want 0 (stderr: %s)", r.code, r.stderr)
			}
			if r.stderr != "" {
				t.Fatalf("stderr = %q, want empty", r.stderr)
			}
			if r.stdout != c.stdout {
				t.Fatalf("stdout = %q, want %q", r.stdout, c.stdout)
			}
		})
	}
}

func TestCLICombinedValueUnitErrors(t *testing.T) {
	cases := map[string][]string{
		"L35 bad grouping": {"1,00K"},
		"L35 unknown unit": {"K1"},
		"bad exponent":     {"1eK"},
		"too many args":    {"1.32MPa", "Pa"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			r := runCLI(t, args...)
			if r.code == 0 {
				t.Fatalf("exit code = 0, want non-zero (stdout: %q)", r.stdout)
			}
			if r.stdout != "" {
				t.Fatalf("stdout = %q, want empty", r.stdout)
			}
			if strings.TrimSpace(r.stderr) == "" {
				t.Fatal("stderr is empty, want an error message")
			}
		})
	}
}
