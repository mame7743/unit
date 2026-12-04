package unit

import "github.com/mame7743/unit/internal/dim"

// Quantity は次元に対応する物理量と、その一貫した SI 単位。
//
// 同じ次元を複数の量が共有する場合（圧力と応力、周波数と放射能、エネルギーと
// トルクなど）は代表 1 件だけを登録する。
type Quantity struct {
	Name string // 物理量の名前（英語）
	SI   string // 一貫した SI 単位の式
	Dim  Dim
}

var quantities = []Quantity{
	// SI 基本量
	{"dimensionless", "1", dim.None},
	{"length", "m", dim.Length},
	{"mass", "kg", dim.Mass},
	{"time", "s", dim.Time},
	{"electric current", "A", dim.Current},
	{"thermodynamic temperature", "K", dim.Temperature},
	{"amount of substance", "mol", dim.Amount},
	{"luminous intensity", "cd", dim.Luminous},

	// 幾何・運動
	{"area", "m^2", dim.Dim{2, 0, 0, 0, 0, 0, 0}},
	{"volume", "m^3", dim.Dim{3, 0, 0, 0, 0, 0, 0}},
	{"second moment of area", "m^4", dim.Dim{4, 0, 0, 0, 0, 0, 0}},
	{"velocity", "m/s", dim.Dim{1, 0, -1, 0, 0, 0, 0}},
	{"acceleration", "m/s^2", dim.Dim{1, 0, -2, 0, 0, 0, 0}},
	{"mass flow rate", "kg/s", dim.Dim{0, 1, -1, 0, 0, 0, 0}},

	// 材料・力学
	{"density", "kg/m^3", dim.Dim{-3, 1, 0, 0, 0, 0, 0}},
	{"momentum", "kg*m/s", dim.Dim{1, 1, -1, 0, 0, 0, 0}},
	{"kinematic viscosity", "m^2/s", dim.Dim{2, 0, -1, 0, 0, 0, 0}},
	{"dynamic viscosity", "Pa*s", dim.Dim{-1, 1, -1, 0, 0, 0, 0}},
	{"surface tension", "N/m", dim.Dim{0, 1, -2, 0, 0, 0, 0}},
	{"force", "N", dim.Force},
	{"pressure", "Pa", dim.Pressure},
	{"energy", "J", dim.Energy},
	{"power", "W", dim.Power},
	{"frequency", "Hz", dim.Frequency},

	// 熱
	{"thermal expansion coefficient", "1/K", dim.Dim{0, 0, 0, 0, -1, 0, 0}},
	{"thermal conductivity", "W/(m*K)", dim.Dim{1, 1, -3, 0, -1, 0, 0}},
	{"specific heat capacity", "J/(kg*K)", dim.Dim{2, 0, -2, 0, -1, 0, 0}},
	{"heat transfer coefficient", "W/(m^2*K)", dim.Dim{0, 1, -3, 0, -1, 0, 0}},
}

// Quantities は物理量の対応表のコピーを返す。
func Quantities() []Quantity {
	out := make([]Quantity, len(quantities))
	copy(out, quantities)
	return out
}

// QuantityOf は次元に対応する代表的な物理量を返す。
func QuantityOf(d Dim) (Quantity, bool) {
	for _, q := range quantities {
		if q.Dim == d {
			return q, true
		}
	}
	return Quantity{}, false
}
