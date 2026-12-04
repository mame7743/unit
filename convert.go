package unit

import (
	"fmt"
	"math"
	"math/big"
)

// Convert は値 v を単位 from から単位 to へ変換する。
//
// v は呼び出し側で解釈済みの float64 なので、°C のオフセットも float64 の
// 丸めで扱う。十進の入力文字列を丸めずに変換したい場合は ParseValueRat と
// ConvertRat を使う。
func Convert(v float64, from, to string) (float64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%w: non-finite value", ErrInvalidNumber)
	}
	return convertRat(new(big.Rat).SetFloat64(v), from, to, true)
}

// ConvertRat は正確な有理数 v を単位 from から単位 to へ変換する。
//
// 10 の累乗は二進小数で表せないため、float64 の倍率を掛け合わせると
// 500 ppm -> % が 0.049999999999999996 になる。有理数なら 0.05 になり、
// 最終的に float64 へ丸める一度だけが誤差になる。また 1e300 Qm -> Rm の
// ように float64 の中間値では桁あふれする組み合わせも扱える。
func ConvertRat(v *big.Rat, from, to string) (float64, error) {
	if v == nil {
		return 0, fmt.Errorf("%w: nil value", ErrInvalidNumber)
	}
	return convertRat(v, from, to, false)
}

// ConvertUnits は解釈済みの単位間で値を変換する。
func ConvertUnits(v float64, from, to Unit) (float64, error) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("%w: non-finite value", ErrInvalidNumber)
	}
	return convertUnitsRat(new(big.Rat).SetFloat64(v), from, to, true)
}

func convertRat(v *big.Rat, from, to string, binaryOffsets bool) (float64, error) {
	f, err := Parse(from)
	if err != nil {
		return 0, err
	}
	t, err := Parse(to)
	if err != nil {
		return 0, err
	}
	return convertUnitsRat(v, f, t, binaryOffsets)
}

// exactConvert は有理数の値を単位間で移す。丸めは行わない。
func exactConvert(v *big.Rat, from, to Unit, binaryOffsets bool) (*big.Rat, error) {
	if from.Dim != to.Dim {
		return nil, fmt.Errorf("%w: %q (%s) cannot be converted to %q (%s)", ErrDimensionMismatch, from.Symbol, from.Dim, to.Symbol, to.Dim)
	}
	if from.simple && to.simple && from.Absolute != to.Absolute {
		return nil, fmt.Errorf("%w: %q cannot be converted to %q", ErrTemperatureMode, from.Symbol, to.Symbol)
	}
	if from.ratio == nil || to.ratio == nil {
		return nil, fmt.Errorf("%w: unit was not built by Parse", ErrUnknownUnit)
	}

	result := new(big.Rat).Mul(v, from.ratio)
	if from.simple && to.simple && from.Absolute && to.Absolute {
		fromOffset, toOffset := from.offsetRatio, to.offsetRatio
		if binaryOffsets {
			fromOffset, toOffset = binaryRat(fromOffset), binaryRat(toOffset)
		}
		result.Add(result, orZero(fromOffset))
		result.Sub(result, orZero(toOffset))
	}
	return result.Quo(result, to.ratio), nil
}

// convertUnitsRat は有理数の値と解釈済みの単位から変換結果を返す。
func convertUnitsRat(v *big.Rat, from, to Unit, binaryOffsets bool) (float64, error) {
	result, err := exactConvert(v, from, to, binaryOffsets)
	if err != nil {
		return 0, err
	}

	out, _ := result.Float64()
	if math.IsInf(out, 0) {
		return 0, fmt.Errorf("%w: %s cannot be represented as %s", ErrOutOfRange, from.Symbol, to.Symbol)
	}
	if out == 0 && result.Sign() != 0 {
		return 0, fmt.Errorf("%w: %s is too small as %s", ErrOutOfRange, from.Symbol, to.Symbol)
	}
	return out, nil
}

// binaryRat は正確な十進の有理数を、float64 に丸めた二進の有理数に変換する。
func binaryRat(r *big.Rat) *big.Rat {
	if r == nil {
		return nil
	}
	f, _ := r.Float64()
	return new(big.Rat).SetFloat64(f)
}

func orZero(r *big.Rat) *big.Rat {
	if r == nil {
		return new(big.Rat)
	}
	return r
}
