package unit

import (
	"fmt"
	"strings"

	"github.com/mame7743/unit/internal/dim"
)

// baseSymbols は Dim の添字順（L, M, T, I, Θ, N, J）に対応する SI 基本単位。
var baseSymbols = [7]string{"m", "kg", "s", "A", "K", "mol", "cd"}

// baseOrder は基本単位を出力する順序。質量を先頭にして "kg*m" と書く。
var baseOrder = []int{1, 0, 2, 3, 4, 5, 6}

// SIBaseUnit は u を SI 基本単位（kg, m, s, A, K, mol, cd）だけで表した単位を返す。
//
//	unit.SIBaseUnit(mustParse("N"))  // kg*m/s^2
//	unit.SIBaseUnit(mustParse("g/cm^3")) // kg/m^3
//
// 温度差の単位は、絶対温度との取り違えを防ぐため ΔK のまま返す。
func SIBaseUnit(u Unit) (Unit, error) {
	if u.ratio == nil {
		return Unit{}, errUnparsedUnit()
	}
	if u.simple && u.Dim == dim.Temperature && !u.Absolute {
		return Parse("ΔK")
	}
	return Parse(baseExpression(u.Dim))
}

// SIDerivedUnit は u を対応する SI 組立単位（N, Pa, J, W, Hz）で表した単位を返す。
// 対応する組立単位がない次元は基本単位で表す。
//
//	unit.SIDerivedUnit(mustParse("N*m"))    // J
//	unit.SIDerivedUnit(mustParse("g/cm^3")) // kg/m^3
func SIDerivedUnit(u Unit) (Unit, error) {
	if u.ratio == nil {
		return Unit{}, errUnparsedUnit()
	}
	if u.simple && u.Dim == dim.Temperature {
		if u.Absolute {
			return Parse("K")
		}
		return Parse("ΔK")
	}
	if q, ok := QuantityOf(u.Dim); ok {
		return Parse(q.SI)
	}
	return Parse(baseExpression(u.Dim))
}

// baseExpression は次元を SI 基本単位だけの式に組み立てる。
func baseExpression(d Dim) string {
	var num, den []string
	for _, i := range baseOrder {
		switch e := d[i]; {
		case e == 1:
			num = append(num, baseSymbols[i])
		case e > 1:
			num = append(num, fmt.Sprintf("%s^%d", baseSymbols[i], e))
		case e == -1:
			den = append(den, baseSymbols[i])
		case e < -1:
			den = append(den, fmt.Sprintf("%s^%d", baseSymbols[i], -e))
		}
	}
	return productExpression(num, den)
}

// productExpression は分母が複数あるときに括弧でくくった単位式を返す。
func productExpression(num, den []string) string {
	switch {
	case len(den) == 0:
		if len(num) == 0 {
			return "1"
		}
		return strings.Join(num, "*")
	case len(num) == 0:
		if len(den) == 1 {
			return "1/" + den[0]
		}
		return "1/(" + strings.Join(den, "*") + ")"
	default:
		if len(den) == 1 {
			return strings.Join(num, "*") + "/" + den[0]
		}
		return strings.Join(num, "*") + "/(" + strings.Join(den, "*") + ")"
	}
}

func errUnparsedUnit() error {
	return fmt.Errorf("%w: unit was not built by Parse", ErrUnknownUnit)
}
