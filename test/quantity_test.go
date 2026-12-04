package test

import (
	"testing"

	"github.com/mame7743/unit"
)

// Q01–Q07: 次元から物理量と一貫した SI 単位を引く。
func TestQuantityOf(t *testing.T) {
	cases := []struct {
		name string
		si   string
		dim  unit.Dim
	}{
		{"dimensionless", "1", unit.Dim{}},
		{"length", "m", unit.Dim{1, 0, 0, 0, 0, 0, 0}},
		{"mass", "kg", unit.Dim{0, 1, 0, 0, 0, 0, 0}},
		{"time", "s", unit.Dim{0, 0, 1, 0, 0, 0, 0}},
		{"thermodynamic temperature", "K", unit.Dim{0, 0, 0, 0, 1, 0, 0}},
		{"area", "m^2", unit.Dim{2, 0, 0, 0, 0, 0, 0}},
		{"volume", "m^3", unit.Dim{3, 0, 0, 0, 0, 0, 0}},
		{"second moment of area", "m^4", unit.Dim{4, 0, 0, 0, 0, 0, 0}},
		{"velocity", "m/s", unit.Dim{1, 0, -1, 0, 0, 0, 0}},
		{"acceleration", "m/s^2", unit.Dim{1, 0, -2, 0, 0, 0, 0}},
		{"kinematic viscosity", "m^2/s", unit.Dim{2, 0, -1, 0, 0, 0, 0}},
		{"mass flow rate", "kg/s", unit.Dim{0, 1, -1, 0, 0, 0, 0}},
		{"density", "kg/m^3", unit.Dim{-3, 1, 0, 0, 0, 0, 0}},
		{"dynamic viscosity", "Pa*s", unit.Dim{-1, 1, -1, 0, 0, 0, 0}},
		{"surface tension", "N/m", unit.Dim{0, 1, -2, 0, 0, 0, 0}},
		{"force", "N", unit.Dim{1, 1, -2, 0, 0, 0, 0}},
		{"pressure", "Pa", unit.Dim{-1, 1, -2, 0, 0, 0, 0}},
		{"energy", "J", unit.Dim{2, 1, -2, 0, 0, 0, 0}},
		{"power", "W", unit.Dim{2, 1, -3, 0, 0, 0, 0}},
		{"frequency", "Hz", unit.Dim{0, 0, -1, 0, 0, 0, 0}},
		{"thermal expansion coefficient", "1/K", unit.Dim{0, 0, 0, 0, -1, 0, 0}},
		{"thermal conductivity", "W/(m*K)", unit.Dim{1, 1, -3, 0, -1, 0, 0}},
		{"specific heat capacity", "J/(kg*K)", unit.Dim{2, 0, -2, 0, -1, 0, 0}},
		{"heat transfer coefficient", "W/(m^2*K)", unit.Dim{0, 1, -3, 0, -1, 0, 0}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q, ok := unit.QuantityOf(c.dim)
			if !ok {
				t.Fatalf("QuantityOf(%v) not found", c.dim)
			}
			if q.Name != c.name {
				t.Fatalf("Name = %q, want %q", q.Name, c.name)
			}
			if q.SI != c.si {
				t.Fatalf("SI = %q, want %q", q.SI, c.si)
			}
			// 表の SI 単位は実際に解釈できる単位式である。
			if _, err := unit.Parse(q.SI); err != nil {
				t.Fatalf("Parse(%q): %v", q.SI, err)
			}
		})
	}
}

// Q07: 表にない次元。
func TestQuantityOfUnknown(t *testing.T) {
	if q, ok := unit.QuantityOf(unit.Dim{5, 0, 0, 0, 0, 0, 0}); ok {
		t.Fatalf("QuantityOf(L^5) = %+v, want not found", q)
	}
}

// Q08: Quantities はコピーを返す。
func TestQuantitiesReturnsCopy(t *testing.T) {
	all := unit.Quantities()
	if len(all) == 0 {
		t.Fatal("Quantities() is empty")
	}
	all[0].Name = "changed"
	if got := unit.Quantities()[0].Name; got == "changed" {
		t.Fatal("Quantities() exposes the internal table")
	}
}

// Q09–Q11: SI 組立単位の選択が物理量の表に従う。
func TestSIDerivedUsesQuantities(t *testing.T) {
	cases := []struct {
		from string
		want string
	}{
		{"Pa*s", "Pa*s"},
		{"W/(m*K)", "W/(m*K)"},
		{"J/(kg*K)", "J/(kg*K)"},
		{"N/m", "N/m"},
		{"1/K", "1/K"},
		{"kg/s", "kg/s"},
		{"m^2/s", "m^2/s"},
		{"m^4", "m^4"},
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

	// 表にない次元は基本単位で表す。
	got, err := unit.SIDerivedUnit(mustParse(t, "m^5"))
	if err != nil {
		t.Fatalf("SIDerivedUnit(m^5): %v", err)
	}
	if got.Symbol != "m^5" {
		t.Fatalf("Symbol = %q, want m^5", got.Symbol)
	}

	// 温度差は量の表ではなく ΔK を返す。
	delta, err := unit.SIDerivedUnit(mustParse(t, "Δ°C"))
	if err != nil {
		t.Fatalf("SIDerivedUnit(Δ°C): %v", err)
	}
	if delta.Symbol != "ΔK" {
		t.Fatalf("Symbol = %q, want ΔK", delta.Symbol)
	}
}
