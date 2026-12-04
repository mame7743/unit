package test

import (
	"errors"
	"testing"

	"github.com/mame7743/unit"
)

// K01–K09: 定数の値と単位。
func TestLookupConstant(t *testing.T) {
	cases := []struct {
		key, name, value, unit string
	}{
		{"c", "speed of light", "299792458", "m/s"},
		{"g0", "standard gravity", "9.80665", "m/s^2"},
		{"atm", "standard atmosphere", "101325", "Pa"},
		{"h", "Planck constant", "6.62607015e-34", "J*s"},
		{"k", "Boltzmann constant", "1.380649e-23", "J/K"},
		{"NA", "Avogadro constant", "6.02214076e23", "1/mol"},
		{"e", "elementary charge", "1.602176634e-19", "A*s"},
		{"R", "molar gas constant", "8.31446261815324", "J/(mol*K)"},
		{"sigma", "Stefan-Boltzmann constant", "5.670374419e-8", "W/(m^2*K^4)"},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			got, ok := unit.LookupConstant(c.key)
			if !ok {
				t.Fatalf("LookupConstant(%q) not found", c.key)
			}
			if got.Name != c.name {
				t.Fatalf("Name = %q, want %q", got.Name, c.name)
			}
			if got.Value != c.value {
				t.Fatalf("Value = %q, want %q", got.Value, c.value)
			}
			if got.Unit != c.unit {
				t.Fatalf("Unit = %q, want %q", got.Unit, c.unit)
			}
			// 値と単位は解釈できる。
			if _, err := unit.ParseValueRat(got.Value); err != nil {
				t.Fatalf("Value %q: %v", got.Value, err)
			}
			if _, err := unit.Parse(got.Unit); err != nil {
				t.Fatalf("Unit %q: %v", got.Unit, err)
			}
		})
	}
}

// K01–K03: 定数の変換は十進の値を保つ。
func TestConstantConvert(t *testing.T) {
	cases := []struct {
		key, to string
		want    float64
	}{
		{"c", "km/s", 299792.458},
		{"g0", "mm/s^2", 9806.65},
		{"atm", "kPa", 101.325},
		{"g0", "m/s^2", 9.80665},
	}
	for _, c := range cases {
		t.Run(c.key+"->"+c.to, func(t *testing.T) {
			got, ok := unit.LookupConstant(c.key)
			if !ok {
				t.Fatalf("LookupConstant(%q) not found", c.key)
			}
			value, err := got.Convert(c.to)
			if err != nil {
				t.Fatalf("Convert(%q): %v", c.to, err)
			}
			approx(t, c.want, value)
		})
	}
}

// K10: 未知の定数。
func TestLookupConstantUnknown(t *testing.T) {
	for _, key := range []string{"nope", "", "G0", "C"} {
		if _, ok := unit.LookupConstant(key); ok {
			t.Fatalf("LookupConstant(%q) found, want not found", key)
		}
	}
}

// K11: Constants はコピーを返す。
func TestConstantsReturnsCopy(t *testing.T) {
	all := unit.Constants()
	if len(all) == 0 {
		t.Fatal("Constants() is empty")
	}
	all[0].Value = "0"
	if got := unit.Constants()[0].Value; got == "0" {
		t.Fatal("Constants() exposes the internal table")
	}
}

// K12: 次元の異なる単位へは変換しない。
func TestConstantDimensionMismatch(t *testing.T) {
	g0, _ := unit.LookupConstant("g0")
	if _, err := g0.Convert("Pa"); !errors.Is(err, unit.ErrDimensionMismatch) {
		t.Fatalf("want ErrDimensionMismatch, got %v", err)
	}
}

// 定数の表示は "値 単位"。
func TestConstantString(t *testing.T) {
	g0, _ := unit.LookupConstant("g0")
	if got := g0.String(); got != "9.80665 m/s^2" {
		t.Fatalf("String = %q, want %q", got, "9.80665 m/s^2")
	}
}
