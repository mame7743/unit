package unit

import (
	"fmt"
	"math"
	"math/big"

	"github.com/mame7743/unit/internal/dim"
	"github.com/mame7743/unit/internal/parser"
	"github.com/mame7743/unit/internal/registry"
)

// Dim は 7 つの SI 基本単位の指数を表す。
// 添字は順に 長さ L, 質量 M, 時間 T, 電流 I, 熱力学温度 Θ, 物質量 N, 光度 J。
type Dim = dim.Dim

// Unit は単一の単位、または "*" "/" "^" で構成した複合単位を表す。
type Unit struct {
	// Dim は SI 基本単位に対する次元。
	Dim Dim
	// Scale は SI 基本単位に対する倍率（温度差の尺度）。表示用の近似値。
	Scale float64
	// Symbol は解釈した単位式そのもの。
	Symbol string
	// Absolute は絶対温度を表す単位かどうか。
	Absolute bool

	// ratio は Scale の正確な値。10 の累乗は二進小数で表せないため、
	// 変換計算はこの有理数を使って誤差を蓄積させない。
	ratio *big.Rat
	// offsetRatio は絶対温度の基点（°C なら 273.15 K）。
	offsetRatio *big.Rat
	// simple は演算子を含まない単一単位かどうか。
	simple bool
}

// IsSimple は演算子を含まない単一単位なら true を返す。
func (u Unit) IsSimple() bool { return u.simple }

func (u Unit) String() string { return u.Symbol }

// Parse は単位式を解釈する。
//
//	"m"           単一単位
//	"N/mm^2"      "*" による積と "/" による商
//	"s^-1"        整数指数（符号付き）
//
// 接頭語は 1 つだけ許す。オフセットを持つ絶対温度単位（°C）は単一単位としてのみ使える。
// 字句解析は internal/lexer、構文解析は internal/parser、記号の解決は
// internal/registry が担当し、この関数は構文木を次元と倍率に評価する。
func Parse(s string) (Unit, error) {
	e, err := parser.Parse(s)
	if err != nil {
		return Unit{}, fmt.Errorf("%w: %s", ErrSyntax, err)
	}
	return evaluate(e)
}

// ParseQuantity は "1,000K" や "1.32MPa" のように値と単位を連結した文字列を
// 値と単位に分ける。値が書かれていなければ 1 とみなす。
//
//	value, u, err := unit.ParseQuantity("1.32MPa")  // 1.32, MPa
//	target, _ := unit.SIDerivedUnit(u)
//	unit.Convert(value, u.Symbol, target.Symbol)
//
// 十進の入力を丸めずに扱いたい場合は ParseQuantityRat を使う。
func ParseQuantity(s string) (float64, Unit, error) {
	value, u, err := ParseQuantityRat(s)
	if err != nil {
		return 0, Unit{}, err
	}
	f, _ := value.Float64()
	return f, u, nil
}

// ParseQuantityRat は ParseQuantity の正確な有理数版。
func ParseQuantityRat(s string) (*big.Rat, Unit, error) {
	q, err := parser.ParseQuantity(s)
	if err != nil {
		return nil, Unit{}, fmt.Errorf("%w: %s", ErrSyntax, err)
	}
	value := new(big.Rat).SetInt64(1)
	if q.Value != "" {
		value, err = ParseValueRat(q.Value)
		if err != nil {
			return nil, Unit{}, err
		}
	}
	u, err := evaluate(q.Unit)
	if err != nil {
		return nil, Unit{}, err
	}
	return value, u, nil
}

// evaluate は構文木を次元と倍率に評価する。
func evaluate(e *parser.Expr) (Unit, error) {
	simple := len(e.Factors) == 1 && e.Factors[0].Exp == 1
	symbol := e.Source
	if symbol == "" {
		// 値だけが書かれた式。"1000" は無次元の 1 として扱う。
		symbol, simple = "1", true
	}
	u := Unit{Symbol: symbol, simple: simple, ratio: new(big.Rat).SetInt64(1)}
	if len(e.Factors) == 0 {
		u.Scale = 1
		return u, nil
	}

	for i, f := range e.Factors {
		r, ok := registry.Lookup(f.Symbol)
		if !ok {
			if simple {
				return Unit{}, fmt.Errorf("%w: %q", ErrUnknownUnit, f.Symbol)
			}
			return Unit{}, fmt.Errorf("%s: %w: %q", e.Source, ErrUnknownUnit, f.Symbol)
		}
		if r.Offset != nil && !simple {
			return Unit{}, fmt.Errorf("%s: %w: %q", e.Source, ErrOffsetUnit, f.Symbol)
		}

		scale, err := ratPow(r.Scale, f.Exp)
		if err != nil {
			return Unit{}, fmt.Errorf("%s: %w", e.Source, err)
		}
		d := r.Dim.Scaled(f.Exp)
		switch {
		case i == 0:
			u.ratio.Set(scale)
			u.Dim = d
		case f.Divide:
			u.ratio.Quo(u.ratio, scale)
			u.Dim = u.Dim.Sub(d)
		default:
			u.ratio.Mul(u.ratio, scale)
			u.Dim = u.Dim.Add(d)
		}
		if simple {
			u.offsetRatio = r.Offset
			u.Absolute = r.Absolute || r.Offset != nil
		}
	}

	scale, err := scaleFloat(u.ratio)
	if err != nil {
		return Unit{}, fmt.Errorf("%s: %w", e.Source, err)
	}
	u.Scale = scale
	return u, nil
}

// ratPow は r の n 乗を返す。n は負でもよい。
func ratPow(r *big.Rat, n int) (*big.Rat, error) {
	const maxExp = 1000
	if n > maxExp || n < -maxExp {
		return nil, fmt.Errorf("%w: exponent %d is too large", ErrOutOfRange, n)
	}
	base := new(big.Rat).Set(r)
	exp := n
	if exp < 0 {
		base.Inv(base)
		exp = -exp
	}
	out := new(big.Rat).SetInt64(1)
	for i := 0; i < exp; i++ {
		out.Mul(out, base)
	}
	return out, nil
}

// scaleFloat は有理数の倍率を表示用の float64 に変換する。
func scaleFloat(r *big.Rat) (float64, error) {
	f, _ := r.Float64()
	if math.IsInf(f, 0) || f == 0 {
		return 0, fmt.Errorf("%w: unit scale is not representable", ErrOutOfRange)
	}
	return f, nil
}
