package test

import (
	"errors"
	"testing"

	"github.com/mame7743/unit"
)

func normalize(t *testing.T, input, property string) unit.Normalized {
	t.Helper()
	m, err := unit.ParseMeasurement(input)
	if err != nil {
		t.Fatalf("ParseMeasurement(%q): %v", input, err)
	}
	p, ok := unit.LookupProperty(property)
	if !ok {
		t.Fatalf("LookupProperty(%q) not found", property)
	}
	n, err := unit.Normalize(m, p)
	if err != nil {
		t.Fatalf("Normalize(%q, %q): %v", input, property, err)
	}
	return n
}

// N10–N16: 物性ごとの検証と保存単位への変換。
func TestNormalize(t *testing.T) {
	cases := []struct {
		input     string
		property  string
		qualifier string
		values    []string
		unit      string
	}{
		{"210 GPa", "youngs_modulus", "exact", []string{"210000000000"}, "Pa"},
		{"250 MPa", "yield_strength", "exact", []string{"250000000"}, "Pa"},
		{"0.3", "poisson_ratio", "exact", []string{"0.3"}, "1"},
		{"7.85 g/cm³", "density", "exact", []string{"7850"}, "kg/m^3"},
		{"190-210 GPa", "youngs_modulus", "range", []string{"190000000000", "210000000000"}, "Pa"},
		{"≥ 250 MPa", "proof_stress_0_2", "gte", []string{"250000000"}, "Pa"},
		{"1420 °C", "melting_point", "exact", []string{"1693.15"}, "K"},
		{"12e-6 1/K", "thermal_expansion", "exact", []string{"0.000012"}, "1/K"},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			n := normalize(t, c.input, c.property)
			if n.Property.Key != c.property {
				t.Fatalf("Property = %q, want %q", n.Property.Key, c.property)
			}
			if n.Qualifier != c.qualifier {
				t.Fatalf("Qualifier = %q, want %q", n.Qualifier, c.qualifier)
			}
			if len(n.Values) != len(c.values) {
				t.Fatalf("Values = %v, want %v", n.Values, c.values)
			}
			for i := range c.values {
				if n.Values[i] != c.values[i] {
					t.Fatalf("Values[%d] = %q, want %q", i, n.Values[i], c.values[i])
				}
			}
			if n.Unit != c.unit {
				t.Fatalf("Unit = %q, want %q", n.Unit, c.unit)
			}
			if n.Raw != c.input {
				t.Fatalf("Raw = %q, want %q", n.Raw, c.input)
			}
		})
	}
}

// N13–N14: 単位から物性を推測しない。次元が違えば拒否する。
func TestNormalizeDimensionMismatch(t *testing.T) {
	cases := []struct{ input, property string }{
		{"210 GPa", "density"},
		{"0.3 MPa", "poisson_ratio"},
		{"7.85 g/cm^3", "youngs_modulus"},
	}
	for _, c := range cases {
		t.Run(c.input+"/"+c.property, func(t *testing.T) {
			m, err := unit.ParseMeasurement(c.input)
			if err != nil {
				t.Fatalf("ParseMeasurement: %v", err)
			}
			p, _ := unit.LookupProperty(c.property)
			if _, err := unit.Normalize(m, p); !errors.Is(err, unit.ErrDimensionMismatch) {
				t.Fatalf("want ErrDimensionMismatch, got %v", err)
			}
		})
	}
}

// N17–N18: CAE 系への出力。
func TestNormalizeTo(t *testing.T) {
	cases := []struct {
		input, property, to string
		want                string
	}{
		{"7.85 g/cm³", "density", "t/mm^3", "0.00000000785"},
		{"210 GPa", "youngs_modulus", "N/mm^2", "210000"},
		{"250 MPa", "yield_strength", "N/mm^2", "250"},
	}
	for _, c := range cases {
		t.Run(c.input+"->"+c.to, func(t *testing.T) {
			m, err := unit.ParseMeasurement(c.input)
			if err != nil {
				t.Fatalf("ParseMeasurement: %v", err)
			}
			p, _ := unit.LookupProperty(c.property)
			n, err := unit.NormalizeTo(m, p, c.to)
			if err != nil {
				t.Fatalf("NormalizeTo: %v", err)
			}
			if n.Values[0] != c.want {
				t.Fatalf("Values[0] = %q, want %q", n.Values[0], c.want)
			}
			if n.Unit != c.to {
				t.Fatalf("Unit = %q, want %q", n.Unit, c.to)
			}
		})
	}
}

// N23: 単位を外から補う。本文にも単位があれば衝突。
func TestNormalizeWithUnitOverride(t *testing.T) {
	m, err := unit.ParseMeasurement("7.85")
	if err != nil {
		t.Fatalf("ParseMeasurement: %v", err)
	}
	p, _ := unit.LookupProperty("density")
	withUnit, err := unit.WithUnit(m, "g/cm^3")
	if err != nil {
		t.Fatalf("WithUnit: %v", err)
	}
	n, err := unit.Normalize(withUnit, p)
	if err != nil {
		t.Fatalf("Normalize: %v", err)
	}
	if n.Values[0] != "7850" {
		t.Fatalf("Values[0] = %q", n.Values[0])
	}

	// 単位の補完で次元が合わなければ拒否する。
	if _, err := unit.Normalize(unit.Measurement{}, p); err == nil {
		t.Fatal("Normalize with an empty measurement succeeded, want error")
	}

	tagged, _ := unit.ParseMeasurement("210 GPa")
	if _, err := unit.WithUnit(tagged, "MPa"); !errors.Is(err, unit.ErrConflictingUnit) {
		t.Fatalf("want ErrConflictingUnit, got %v", err)
	}
}

// N21–N22: 物性の対応表。
func TestProperties(t *testing.T) {
	p, ok := unit.LookupProperty("youngs_modulus")
	if !ok {
		t.Fatal("LookupProperty(youngs_modulus) not found")
	}
	if p.Unit != "Pa" {
		t.Fatalf("Unit = %q, want Pa", p.Unit)
	}
	if got := p.Dimension.String(); got != "L^-1*M*T^-2" {
		t.Fatalf("Dimension = %q", got)
	}

	all := unit.Properties()
	if len(all) == 0 {
		t.Fatal("Properties() is empty")
	}
	for _, def := range all {
		u, err := unit.Parse(def.Unit)
		if err != nil {
			t.Fatalf("%s: Parse(%q): %v", def.Key, def.Unit, err)
		}
		if u.Dim != def.Dimension {
			t.Fatalf("%s: unit %q has dimension %v, want %v", def.Key, def.Unit, u.Dim, def.Dimension)
		}
	}
	all[0].Key = "changed"
	if unit.Properties()[0].Key == "changed" {
		t.Fatal("Properties() exposes the internal table")
	}

	if _, ok := unit.LookupProperty("nope"); ok {
		t.Fatal("LookupProperty(nope) found, want not found")
	}
}

// エラーを機械可読なコードにする。
func TestErrorCode(t *testing.T) {
	cases := []struct {
		err  error
		code string
	}{
		{unit.ErrDimensionMismatch, "dimension_mismatch"},
		{unit.ErrUnknownUnit, "unknown_unit"},
		{unit.ErrSyntax, "syntax"},
		{unit.ErrInvalidNumber, "invalid_number"},
		{unit.ErrUnknownProperty, "unknown_property"},
		{unit.ErrConflictingUnit, "conflicting_units"},
		{errors.New("other"), "error"},
	}
	for _, c := range cases {
		if got := unit.ErrorCode(c.err); got != c.code {
			t.Fatalf("ErrorCode(%v) = %q, want %q", c.err, got, c.code)
		}
	}
}
