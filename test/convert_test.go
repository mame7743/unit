package test

import (
	"errors"
	"math"
	"testing"

	"github.com/mame7743/unit"
)

func mustConvert(t *testing.T, v float64, from, to string) float64 {
	t.Helper()
	got, err := unit.Convert(v, from, to)
	if err != nil {
		t.Fatalf("Convert(%v, %q, %q): unexpected error: %v", v, from, to, err)
	}
	return got
}

// C01–C05: 倍率変換の正常系。
func TestConvertScaling(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from, to string
		want     float64
	}{
		{"C01 km to m", 1, "km", "m", 1000},
		{"C01 m to km", 1, "m", "km", 0.001},
		{"C02 m to cm", 2.5, "m", "cm", 250},
		{"C02 kg to mg", 1, "kg", "mg", 1000000},
		{"C03 MPa to kPa", 1, "MPa", "kPa", 1000},
		{"C03 mPa to Pa", 1, "mPa", "Pa", 0.001},
		{"C04 same unit", 3.5, "A", "A", 3.5},
		{"C04 zero", 0, "mm", "m", 0},
		{"C04 negative", -2, "kN", "N", -2000},
		{"C05 quetta", 1, "Qm", "m", 1e30},
		{"C05 quecto", 1, "qm", "m", 1e-30},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			approx(t, c.want, mustConvert(t, c.value, c.from, c.to))
		})
	}
}

// C06: 値がゼロでも次元を検証する。
func TestC06DimensionMismatch(t *testing.T) {
	cases := []struct {
		value    float64
		from, to string
	}{
		{1, "m", "s"},
		{0, "Pa", "N"},
	}
	for _, c := range cases {
		t.Run(c.from+"->"+c.to, func(t *testing.T) {
			if _, err := unit.Convert(c.value, c.from, c.to); !errors.Is(err, unit.ErrDimensionMismatch) {
				t.Fatalf("want ErrDimensionMismatch, got %v", err)
			}
		})
	}
}

// C07: 未登録単位は同じ記号への変換でも検証する。
func TestC07UnknownUnits(t *testing.T) {
	cases := [][2]string{
		{"foo", "m"},
		{"m", "foo"},
		{"foo", "foo"},
	}
	for _, c := range cases {
		t.Run(c[0]+"->"+c[1], func(t *testing.T) {
			if _, err := unit.Convert(1, c[0], c[1]); !errors.Is(err, unit.ErrUnknownUnit) {
				t.Fatalf("want ErrUnknownUnit, got %v", err)
			}
		})
	}
}

// C08: 非有限な入力は拒否する。
func TestC08RejectNonFinite(t *testing.T) {
	values := map[string]float64{
		"NaN":  math.NaN(),
		"+Inf": math.Inf(1),
		"-Inf": math.Inf(-1),
	}
	for name, v := range values {
		t.Run(name, func(t *testing.T) {
			if _, err := unit.Convert(v, "m", "mm"); !errors.Is(err, unit.ErrInvalidNumber) {
				t.Fatalf("want ErrInvalidNumber, got %v", err)
			}
		})
	}
}

// C09: 往復変換で元の値に戻る。
func TestC09RoundTrip(t *testing.T) {
	original := 2.3
	metres := mustConvert(t, original, "mm", "m")
	back := mustConvert(t, metres, "m", "mm")
	approx(t, original, back)
}

// D01–D06: 複合単位の変換。
func TestCompoundUnits(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from, to string
		want     float64
	}{
		{"D01 N to kg*m/s^2", 1, "N", "kg*m/s^2", 1},
		{"D01 Pa to N/m^2", 1, "Pa", "N/m^2", 1},
		{"D02 J to N*m", 1, "J", "N*m", 1},
		{"D02 W to J/s", 1, "W", "J/s", 1},
		{"D02 Hz to s^-1", 1, "Hz", "s^-1", 1},
		{"D03 mm^2 to m^2", 1, "mm^2", "m^2", 1e-6},
		{"D03 cm^3 to m^3", 1, "cm^3", "m^3", 1e-6},
		{"D04 m/ms to m/s", 1, "m/ms", "m/s", 1000},
		{"D04 ms^-1 to s^-1", 1, "ms^-1", "s^-1", 1000},
		{"D05 N/mm^2 to MPa", 1, "N/mm^2", "MPa", 1},
		{"D05 g/cm^3 to kg/m^3", 1, "g/cm^3", "kg/m^3", 1000},
		{"D06 mm/mm to 1", 1, "mm/mm", "1", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			approx(t, c.want, mustConvert(t, c.value, c.from, c.to))
		})
	}
}

// D07: 複合単位間の次元不一致。
func TestD07CompoundDimensionMismatch(t *testing.T) {
	cases := [][2]string{
		{"m^2", "m"},
		{"N*m", "Pa"},
	}
	for _, c := range cases {
		t.Run(c[0]+"->"+c[1], func(t *testing.T) {
			if _, err := unit.Convert(1, c[0], c[1]); !errors.Is(err, unit.ErrDimensionMismatch) {
				t.Fatalf("want ErrDimensionMismatch, got %v", err)
			}
		})
	}
}

// D08: 不正な単位式。
func TestD08InvalidExpressions(t *testing.T) {
	for _, expr := range []string{"m/", "m**s", "m^", "m^1.5"} {
		t.Run(expr, func(t *testing.T) {
			if _, err := unit.Parse(expr); err == nil {
				t.Fatalf("Parse(%q) succeeded, want error", expr)
			}
		})
	}
}

// D09–D10: 括弧を使った単位式。
func TestParentheses(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from, to string
		want     float64
	}{
		{"D09 base expression", 1, "kg/(m*s^2)", "Pa", 1},
		{"D09 group in denominator", 1, "N/(m^2)", "Pa", 1},
		{"D09 group exponent", 1, "(m/s)^2", "m^2/s^2", 1},
		{"D09 prefixed group", 1, "(mm)^2", "m^2", 1e-6},
		{"D09 negative group exponent", 1, "(m/s)^-1", "s/m", 1},
		{"D10 reciprocal of reciprocal", 1, "1/(1/s)", "s", 1},
		{"D10 derived unit in group", 1, "(J/s)", "W", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			approx(t, c.want, mustConvert(t, c.value, c.from, c.to))
		})
	}
}

// D11: 括弧の対応が取れない式。
func TestD11InvalidParentheses(t *testing.T) {
	for _, expr := range []string{"(m", "m)", "m/()", "(m)^", "(m)^1.5", ")m("} {
		t.Run(expr, func(t *testing.T) {
			if _, err := unit.Parse(expr); !errors.Is(err, unit.ErrSyntax) {
				t.Fatalf("Parse(%q): want ErrSyntax, got %v", expr, err)
			}
		})
	}
}
