package test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/mame7743/unit"
)

// P01–P12: 値と単位を連結した文字列。
func TestParseQuantity(t *testing.T) {
	cases := []struct {
		input string
		value float64
		unit  string
	}{
		{"1,000K", 1000, "K"},
		{"1.32MPa", 1.32, "MPa"},
		{"210GPa", 210, "GPa"},
		{"-2.5e-3mm", -2.5e-3, "mm"},
		{"1e3Pa", 1000, "Pa"},
		{"2.5mm^2", 2.5, "mm^2"},
		{"1 N/mm^2", 1, "N/mm^2"},
		{"1.32 MPa", 1.32, "MPa"},
		{"7,850kg/m^3", 7850, "kg/m^3"},
		{"9.80665m/s^2", 9.80665, "m/s^2"},
		{"1/K", 1, "1/K"},
		{"1", 1, "1"},
		{"1000", 1000, "1"},
		{"20°C", 20, "°C"},
		{"2(kg*m/s^2)", 2, "(kg*m/s^2)"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			value, u, err := unit.ParseQuantity(c.input)
			if err != nil {
				t.Fatalf("ParseQuantity(%q): %v", c.input, err)
			}
			approx(t, c.value, value)
			if u.Symbol != c.unit {
				t.Fatalf("unit = %q, want %q", u.Symbol, c.unit)
			}
		})
	}
}

// P12: 取り出した単位はそのまま変換に使える。
func TestParseQuantityConvert(t *testing.T) {
	value, u, err := unit.ParseQuantity("20°C")
	if err != nil {
		t.Fatalf("ParseQuantity: %v", err)
	}
	got, err := unit.Convert(value, u.Symbol, "K")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}
	approx(t, 293.15, got)
}

// P13: 連結表記でも十進の値を保つ。
func TestParseQuantityRat(t *testing.T) {
	value, u, err := unit.ParseQuantityRat("-2.5e-3mm")
	if err != nil {
		t.Fatalf("ParseQuantityRat: %v", err)
	}
	if want := big.NewRat(-1, 400); value.Cmp(want) != 0 {
		t.Fatalf("value = %s, want %s", value.RatString(), want.RatString())
	}
	if u.Symbol != "mm" {
		t.Fatalf("unit = %q, want mm", u.Symbol)
	}
}

// P14: 数値または単位として不正な入力。
func TestParseQuantityRejected(t *testing.T) {
	cases := map[string]string{
		"1,00K":  "number",
		"1eK":    "number",
		"K1":     "unit",
		"1 000K": "syntax",
		"1,000/": "syntax",
		"":       "syntax",
	}
	for input, kind := range cases {
		t.Run(input, func(t *testing.T) {
			_, _, err := unit.ParseQuantity(input)
			if err == nil {
				t.Fatalf("ParseQuantity(%q) succeeded, want error", input)
			}
			switch kind {
			case "number":
				if !errors.Is(err, unit.ErrInvalidNumber) {
					t.Fatalf("want ErrInvalidNumber, got %v", err)
				}
			case "unit":
				if !errors.Is(err, unit.ErrUnknownUnit) {
					t.Fatalf("want ErrUnknownUnit, got %v", err)
				}
			default:
				if !errors.Is(err, unit.ErrSyntax) {
					t.Fatalf("want ErrSyntax, got %v", err)
				}
			}
		})
	}
}
