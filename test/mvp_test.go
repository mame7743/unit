package test

import (
	"errors"
	"testing"

	"github.com/mame7743/unit"
)

// M01–M10: 構造解析で使う材料物性。
func TestMaterialProperties(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from, to string
		want     float64
	}{
		{"M01 young's modulus", 210, "GPa", "N/mm^2", 210000},
		{"M02 shear modulus", 80, "GPa", "MPa", 80000},
		{"M03 bulk modulus", 160, "GPa", "Pa", 1.6e11},
		{"M04 yield stress", 250, "MPa", "N/mm^2", 250},
		{"M04 tensile strength", 400, "MPa", "Pa", 4e8},
		{"M05 density from datasheet", 7.85, "g/cm^3", "kg/m^3", 7850},
		{"M06 density to mm-t system", 7850, "kg/m^3", "t/mm^3", 7.85e-9},
		{"M07 density back to SI", 7.85e-9, "t/mm^3", "kg/m^3", 7850},
		{"M07 kg per mm^3", 7850, "kg/m^3", "kg/mm^3", 7.85e-6},
		{"M08 poisson ratio", 0.3, "1", "1", 0.3},
		{"M08 strain", 0.002, "1", "1", 0.002},
		{"M10 ton-mm coherence", 1, "t*mm/s^2", "N", 1},
		{"M10 stress coherence", 1, "N/mm^2", "MPa", 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			approx(t, c.want, mustConvert(t, c.value, c.from, c.to))
		})
	}
}

// M09: 物性の次元取り違えを拒否する。
func TestM09MaterialDimensionMismatch(t *testing.T) {
	cases := []struct {
		value    float64
		from, to string
	}{
		{210, "GPa", "kg/m^3"},
		{0.3, "1", "MPa"},
	}
	for _, c := range cases {
		t.Run(c.from+"->"+c.to, func(t *testing.T) {
			if _, err := unit.Convert(c.value, c.from, c.to); !errors.Is(err, unit.ErrDimensionMismatch) {
				t.Fatalf("want ErrDimensionMismatch, got %v", err)
			}
		})
	}
}

// M12–M17: 温度・温度差・割合・線膨張係数。
func TestTemperatureAndRatio(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		from, to string
		want     float64
	}{
		{"M12 celsius to kelvin", 0, "°C", "K", 273.15},
		{"M12 kelvin to celsius", 273.15, "K", "°C", 0},
		{"M13 negative celsius", -40, "°C", "K", 233.15},
		{"M13 absolute zero", 0, "K", "°C", -273.15},
		{"M14 delta celsius to delta kelvin", 20, "Δ°C", "ΔK", 20},
		{"M14 negative delta kelvin", -20, "ΔK", "Δ°C", -20},
		{"M16 ppm per kelvin", 12, "ppm/K", "1/K", 1.2e-5},
		{"M16 ppm per delta celsius", 12, "ppm/K", "1/Δ°C", 1.2e-5},
		{"M17 ppm to dimensionless", 1, "ppm", "1", 1e-6},
		{"M17 ppm to percent", 500, "ppm", "%", 0.05},
		{"M17 percent to ppm", 1, "%", "ppm", 10000},
		{"M17 ppm to ppb", 1, "ppm", "ppb", 1000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			approx(t, c.want, mustConvert(t, c.value, c.from, c.to))
		})
	}
}

// M15: 温度と温度差を混同しない。
func TestM15TemperatureModeMismatch(t *testing.T) {
	cases := [][2]string{
		{"°C", "ΔK"},
		{"Δ°C", "K"},
	}
	for _, c := range cases {
		t.Run(c[0]+"->"+c[1], func(t *testing.T) {
			if _, err := unit.Convert(20, c[0], c[1]); err == nil {
				t.Fatalf("Convert succeeded, want error")
			}
		})
	}
}

// M16: オフセット単位は複合単位に使えない。
func TestM16OffsetUnitInCompound(t *testing.T) {
	if _, err := unit.Convert(12, "ppm/°C", "1/K"); !errors.Is(err, unit.ErrOffsetUnit) {
		t.Fatalf("want ErrOffsetUnit, got %v", err)
	}
}

// M18: 無次元比を質量濃度として扱わない。
func TestM18RatioIsNotConcentration(t *testing.T) {
	if _, err := unit.Convert(1, "ppm", "kg/m^3"); !errors.Is(err, unit.ErrDimensionMismatch) {
		t.Fatalf("want ErrDimensionMismatch, got %v", err)
	}
}
