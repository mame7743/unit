// Package property は物性値の定義（期待次元と保存単位）を持つ。
package property

import "github.com/mame7743/unit/internal/dim"

// Property は物性の定義。Dimension は期待する次元、Unit は保存単位。
type Property struct {
	Key       string
	Name      string
	Dimension dim.Dim
	Unit      string
}

var properties = []Property{
	{"youngs_modulus", "Young's modulus", dim.Pressure, "Pa"},
	{"shear_modulus", "shear modulus", dim.Pressure, "Pa"},
	{"bulk_modulus", "bulk modulus", dim.Pressure, "Pa"},
	{"poisson_ratio", "Poisson's ratio", dim.None, "1"},
	{"density", "density", dim.Dim{-3, 1, 0, 0, 0, 0, 0}, "kg/m^3"},
	{"yield_strength", "yield strength", dim.Pressure, "Pa"},
	{"tensile_strength", "tensile strength", dim.Pressure, "Pa"},
	{"proof_stress_0_2", "0.2% proof stress", dim.Pressure, "Pa"},
	{"thermal_expansion", "coefficient of thermal expansion", dim.Dim{0, 0, 0, 0, -1, 0, 0}, "1/K"},
	{"specific_heat", "specific heat capacity", dim.Dim{2, 0, -2, 0, -1, 0, 0}, "J/(kg*K)"},
	{"thermal_conductivity", "thermal conductivity", dim.Dim{1, 1, -3, 0, -1, 0, 0}, "W/(m*K)"},
	{"melting_point", "melting point", dim.Temperature, "K"},
	{"max_service_temperature", "maximum service temperature", dim.Temperature, "K"},
}

// All は物性の対応表のコピーを返す。
func All() []Property {
	out := make([]Property, len(properties))
	copy(out, properties)
	return out
}

// Lookup はキーで物性を引く。大文字・小文字は区別する。
func Lookup(key string) (Property, bool) {
	for _, p := range properties {
		if p.Key == key {
			return p, true
		}
	}
	return Property{}, false
}
