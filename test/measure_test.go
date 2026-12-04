package test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/mame7743/unit"
)

func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("invalid rational " + s)
	}
	return r
}

// N01–N08: 測定値の表記。
func TestParseMeasurement(t *testing.T) {
	cases := []struct {
		input     string
		qualifier string
		value     string
		upper     string
		unit      string
	}{
		{"210GPa", "exact", "210", "", "GPa"},
		{"≥ 250 MPa", "gte", "250", "", "MPa"},
		{">=250MPa", "gte", "250", "", "MPa"},
		{"<= 5 mm", "lte", "5", "", "mm"},
		{"> 0.2", "gt", "0.2", "", "1"},
		{"190–210 GPa", "range", "190", "210", "GPa"},
		{"190-210GPa", "range", "190", "210", "GPa"},
		{"190 - 210 GPa", "range", "190", "210", "GPa"},
		{"-40 °C", "exact", "-40", "", "°C"},
		{"1e-3m", "exact", "1/1000", "", "m"},
		{"−40 °C", "exact", "-40", "", "°C"},
		{"kg·m⁻³", "exact", "1", "", "kg*m^-3"},
		{"N/mm²", "exact", "1", "", "N/mm^2"},
		{"1,000K", "exact", "1000", "", "K"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			m, err := unit.ParseMeasurement(c.input)
			if err != nil {
				t.Fatalf("ParseMeasurement(%q): %v", c.input, err)
			}
			if m.Qualifier != c.qualifier {
				t.Fatalf("Qualifier = %q, want %q", m.Qualifier, c.qualifier)
			}
			if m.Value.Cmp(rat(c.value)) != 0 {
				t.Fatalf("Value = %s, want %s", m.Value.RatString(), c.value)
			}
			if c.upper == "" {
				if m.Upper != nil {
					t.Fatalf("Upper = %s, want nil", m.Upper.RatString())
				}
			} else if m.Upper == nil || m.Upper.Cmp(rat(c.upper)) != 0 {
				t.Fatalf("Upper = %v, want %s", m.Upper, c.upper)
			}
			if m.Unit.Symbol != c.unit {
				t.Fatalf("Unit = %q, want %q", m.Unit.Symbol, c.unit)
			}
			if m.Raw != c.input {
				t.Fatalf("Raw = %q, want %q", m.Raw, c.input)
			}
		})
	}
}

// N09: 不正な測定値。
func TestParseMeasurementRejected(t *testing.T) {
	for _, input := range []string{"≥", "190-", "", "≥ 190-210 GPa", "190-abc GPa"} {
		t.Run(input, func(t *testing.T) {
			if _, err := unit.ParseMeasurement(input); err == nil {
				t.Fatalf("ParseMeasurement(%q) succeeded, want error", input)
			}
		})
	}
}

func TestMeasurementIsRange(t *testing.T) {
	single, _ := unit.ParseMeasurement("210 GPa")
	if single.IsRange() {
		t.Fatal("210 GPa should not be a range")
	}
	r, _ := unit.ParseMeasurement("190-210 GPa")
	if !r.IsRange() {
		t.Fatal("190-210 GPa should be a range")
	}
}

// N07: Unicode 表記の単位が正規化される。
func TestMessageUnitNotation(t *testing.T) {
	cases := map[string]string{
		"N/mm²":   "N/mm^2",
		"kg·m⁻³":  "kg*m^-3",
		"s⁻¹":     "s^-1",
		"m⋅s⁻²":   "m*s^-2",
		"kg×m/s²": "kg*m/s^2",
	}
	for input, want := range cases {
		t.Run(input, func(t *testing.T) {
			u, err := unit.Parse(input)
			if err != nil {
				t.Fatalf("Parse(%q): %v", input, err)
			}
			if u.Symbol != want {
				t.Fatalf("Symbol = %q, want %q", u.Symbol, want)
			}
			plain, err := unit.Parse(want)
			if err != nil {
				t.Fatalf("Parse(%q): %v", want, err)
			}
			if u.Dim != plain.Dim || u.Scale != plain.Scale {
				t.Fatalf("Dim/Scale = %v/%v, want %v/%v", u.Dim, u.Scale, plain.Dim, plain.Scale)
			}
		})
	}
}

// 不正な上付き指数は構文エラー。
func TestNotationErrors(t *testing.T) {
	for _, input := range []string{"m^", "m⁻", "m²³x"} {
		if _, err := unit.Parse(input); err == nil {
			t.Fatalf("Parse(%q) succeeded, want error", input)
		}
	}
}

var _ = errors.Is
