package unit

import (
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Normalized は物性の保存単位に変換した結果。Values は正確な十進文字列で、
// 単一値なら 1 件、範囲なら下限と上限の 2 件になる。
type Normalized struct {
	Property  Property
	Qualifier string
	Values    []string
	Unit      string
	Raw       string
}

// Normalize は測定値を物性の保存単位へ変換する。次元が一致しなければ拒否する。
func Normalize(m Measurement, p Property) (Normalized, error) {
	return NormalizeTo(m, p, p.Unit)
}

// NormalizeTo は保存単位を指定して変換する。CAE 系（N-mm-t-s）へ出す場合に使う。
func NormalizeTo(m Measurement, p Property, unitText string) (Normalized, error) {
	if m.Value == nil {
		return Normalized{}, fmt.Errorf("%w: %q has no value", ErrInvalidNumber, m.Raw)
	}
	if m.Unit.Dim != p.Dimension {
		return Normalized{}, fmt.Errorf("%w: %q (%s) is not %s (%s)",
			ErrDimensionMismatch, m.Raw, m.Unit.Dim, p.Key, p.Dimension)
	}
	target, err := Parse(unitText)
	if err != nil {
		return Normalized{}, err
	}
	if target.Dim != p.Dimension {
		return Normalized{}, fmt.Errorf("%w: %q (%s) is not %s (%s)",
			ErrDimensionMismatch, unitText, target.Dim, p.Key, p.Dimension)
	}

	values := make([]string, 0, 2)
	lower, err := exactConvert(m.Value, m.Unit, target, false)
	if err != nil {
		return Normalized{}, err
	}
	values = append(values, FormatRat(lower))
	if m.Upper != nil {
		upper, err := exactConvert(m.Upper, m.Unit, target, false)
		if err != nil {
			return Normalized{}, err
		}
		values = append(values, FormatRat(upper))
	}
	return Normalized{Property: p, Qualifier: m.Qualifier, Values: values, Unit: target.Symbol, Raw: m.Raw}, nil
}

// ErrorCode はエラーを機械可読なコードに変換する。
func ErrorCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, ErrSyntax):
		return "syntax"
	case errors.Is(err, ErrUnknownUnit):
		return "unknown_unit"
	case errors.Is(err, ErrDimensionMismatch):
		return "dimension_mismatch"
	case errors.Is(err, ErrOffsetUnit):
		return "offset_unit"
	case errors.Is(err, ErrTemperatureMode):
		return "temperature_mode"
	case errors.Is(err, ErrInvalidNumber):
		return "invalid_number"
	case errors.Is(err, ErrOutOfRange):
		return "out_of_range"
	case errors.Is(err, ErrUnknownQuantity):
		return "unknown_quantity"
	case errors.Is(err, ErrUnknownConstant):
		return "unknown_constant"
	case errors.Is(err, ErrUnknownProperty):
		return "unknown_property"
	case errors.Is(err, ErrConflictingUnit):
		return "conflicting_units"
	default:
		return "error"
	}
}

// FormatRat は有理数を正確な十進文字列にする。有限小数でなければ float64 の
// 最短表記にフォールバックする。変換に使う倍率は 10 の累乗なので、通常は
// 誤差のない十進文字列になる。
func FormatRat(r *big.Rat) string {
	d := new(big.Int).Set(r.Denom())
	twos, fives := 0, 0
	two, five := big.NewInt(2), big.NewInt(5)
	for new(big.Int).Mod(d, two).Sign() == 0 {
		d.Div(d, two)
		twos++
	}
	for new(big.Int).Mod(d, five).Sign() == 0 {
		d.Div(d, five)
		fives++
	}
	if d.Cmp(big.NewInt(1)) != 0 {
		f, _ := r.Float64()
		return FormatValue(f)
	}
	digits := twos
	if fives > digits {
		digits = fives
	}
	s := r.FloatString(digits)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimSuffix(s, ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
