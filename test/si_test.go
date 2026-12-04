package test

import (
	"errors"
	"testing"

	"github.com/mame7743/unit"
)

// S01–S08: SI 基本単位だけで表した形。
func TestSIBaseUnit(t *testing.T) {
	cases := []struct {
		from string
		want string
	}{
		{"N", "kg*m/s^2"},
		{"Pa", "kg/(m*s^2)"},
		{"J", "kg*m^2/s^2"},
		{"W", "kg*m^2/s^3"},
		{"Hz", "1/s"},
		{"N/mm^2", "kg/(m*s^2)"},
		{"N*m", "kg*m^2/s^2"},
		{"g/cm^3", "kg/m^3"},
		{"km", "m"},
		{"t", "kg"},
		{"1/K", "1/K"},
		{"ppm", "1"},
		{"°C", "K"},
		{"Δ°C", "ΔK"},
	}
	for _, c := range cases {
		t.Run(c.from, func(t *testing.T) {
			from := mustParse(t, c.from)
			got, err := unit.SIBaseUnit(from)
			if err != nil {
				t.Fatalf("SIBaseUnit(%q): %v", c.from, err)
			}
			if got.Symbol != c.want {
				t.Fatalf("Symbol = %q, want %q", got.Symbol, c.want)
			}
			if got.Dim != from.Dim {
				t.Fatalf("Dim = %v, want %v", got.Dim, from.Dim)
			}
			// 返した単位は変換先としてそのまま使える。
			if _, err := unit.Convert(1, c.from, got.Symbol); err != nil {
				t.Fatalf("Convert to %q: %v", got.Symbol, err)
			}
		})
	}
}

// S09–S11: SI 組立単位で表した形。対応がなければ基本単位へ落とす。
func TestSIDerivedUnit(t *testing.T) {
	cases := []struct {
		from string
		want string
	}{
		{"N*m", "J"},
		{"kg*m/s^2", "N"},
		{"kg/(m*s^2)", "Pa"},
		{"1/s", "Hz"},
		{"MPa", "Pa"},
		{"N/mm^2", "Pa"},
		{"g/cm^3", "kg/m^3"},
		{"km", "m"},
		{"kg", "kg"},
		{"ppm", "1"},
		{"1", "1"},
		{"°C", "K"},
		{"Δ°C", "ΔK"},
	}
	for _, c := range cases {
		t.Run(c.from, func(t *testing.T) {
			got, err := unit.SIDerivedUnit(mustParse(t, c.from))
			if err != nil {
				t.Fatalf("SIDerivedUnit(%q): %v", c.from, err)
			}
			if got.Symbol != c.want {
				t.Fatalf("Symbol = %q, want %q", got.Symbol, c.want)
			}
		})
	}
}

// S12: SI 表現へ値を変換する。
func TestSIConversion(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from     string
		derived  bool
		wantUnit string
		want     float64
	}{
		{"S12 stress to Pa", 1, "N/mm^2", true, "Pa", 1e6},
		{"S12 modulus to Pa", 210, "GPa", true, "Pa", 2.1e11},
		{"S12 density to base", 7.85, "g/cm^3", false, "kg/m^3", 7850},
		{"S12 force to base", 1, "N", false, "kg*m/s^2", 1},
		{"S12 ratio to dimensionless", 500, "ppm", false, "1", 5e-4},
		{"S12 celsius to kelvin", 0, "°C", false, "K", 273.15},
		{"S12 temperature difference", 20, "Δ°C", false, "ΔK", 20},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			from := mustParse(t, c.from)
			var target unit.Unit
			var err error
			if c.derived {
				target, err = unit.SIDerivedUnit(from)
			} else {
				target, err = unit.SIBaseUnit(from)
			}
			if err != nil {
				t.Fatalf("target unit: %v", err)
			}
			if target.Symbol != c.wantUnit {
				t.Fatalf("target = %q, want %q", target.Symbol, c.wantUnit)
			}
			approx(t, c.want, mustConvert(t, c.value, c.from, target.Symbol))
		})
	}
}

// S13: Parse を通していない Unit は SI 表現にできない。
func TestSIUnitRequiresParsedUnit(t *testing.T) {
	if _, err := unit.SIBaseUnit(unit.Unit{}); !errors.Is(err, unit.ErrUnknownUnit) {
		t.Fatalf("SIBaseUnit(zero): want ErrUnknownUnit, got %v", err)
	}
	if _, err := unit.SIDerivedUnit(unit.Unit{}); !errors.Is(err, unit.ErrUnknownUnit) {
		t.Fatalf("SIDerivedUnit(zero): want ErrUnknownUnit, got %v", err)
	}
}
