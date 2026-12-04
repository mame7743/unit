package unit

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

// 測定値の qualifier。値が下限・上限・範囲であることを表す。
const (
	QualifierExact  = "exact"
	QualifierGT     = "gt"
	QualifierGTE    = "gte"
	QualifierLT     = "lt"
	QualifierLTE    = "lte"
	QualifierApprox = "approx"
	QualifierRange  = "range"
)

// Measurement は資料から抽出した値と単位。範囲の場合は Upper が入る。
type Measurement struct {
	Raw       string
	Qualifier string
	Value     *big.Rat
	Upper     *big.Rat
	Unit      Unit
}

// IsRange は範囲の測定値なら true を返す。
func (m Measurement) IsRange() bool { return m.Upper != nil }

var qualifierPrefixes = []struct {
	prefix string
	name   string
}{
	{">=", QualifierGTE}, {"≥", QualifierGTE},
	{"<=", QualifierLTE}, {"≤", QualifierLTE},
	{">", QualifierGT}, {"<", QualifierLT},
	{"~", QualifierApprox}, {"≈", QualifierApprox},
}

// ParseMeasurement は "210GPa"、"≥ 250 MPa"、"190–210 GPa" のような測定値を読む。
//
// 値と単位の解釈は ParseQuantityRat に任せ、ここでは qualifier と範囲を扱う。
// 範囲の区切りは en dash と、両側が数値として読めるハイフンだけを認めるので、
// "-40 °C" や "1e-3m" を範囲と誤認しない。
func ParseMeasurement(s string) (Measurement, error) {
	m := Measurement{Raw: s, Qualifier: QualifierExact}
	text := strings.TrimSpace(s)
	if text == "" {
		return Measurement{}, fmt.Errorf("%w: empty measurement", ErrInvalidNumber)
	}
	for _, q := range qualifierPrefixes {
		rest, ok := strings.CutPrefix(text, q.prefix)
		if !ok {
			continue
		}
		m.Qualifier = q.name
		text = strings.TrimSpace(rest)
		break
	}
	if text == "" {
		return Measurement{}, fmt.Errorf("%w: %q has no value", ErrInvalidNumber, s)
	}

	value, u, singleErr := ParseQuantityRat(text)
	if singleErr == nil {
		m.Value, m.Unit = value, u
		return m, nil
	}
	if m.Qualifier != QualifierExact {
		// "≥ 190-210 GPa" のような下限付きの範囲は扱わない。
		return Measurement{}, singleErr
	}

	lower, upper, err := parseRange(text)
	if err != nil {
		return Measurement{}, singleErr
	}
	m.Qualifier = QualifierRange
	m.Value, m.Upper, m.Unit = lower.value, upper.value, upper.unit
	return m, nil
}

// rangeValue は範囲の片側を、単位を揃えた値として持つ。
type rangeValue struct {
	value *big.Rat
	unit  Unit
}

// parseRange は範囲表記を読み、両側を同じ単位に揃えて返す。
func parseRange(text string) (rangeValue, rangeValue, error) {
	loText, hiText, ok := splitRange(text)
	if !ok {
		return rangeValue{}, rangeValue{}, fmt.Errorf("%w: %q is not a range", ErrInvalidNumber, text)
	}
	loValue, loUnit, err := ParseQuantityRat(loText)
	if err != nil {
		return rangeValue{}, rangeValue{}, err
	}
	hiValue, hiUnit, err := ParseQuantityRat(hiText)
	if err != nil {
		return rangeValue{}, rangeValue{}, err
	}

	// 単位は片側だけに書かれることが多い。単位のない側はもう一方の単位で
	// 書かれているとみなす。両方に単位がある場合は次元を揃えて変換する。
	switch {
	case loUnit.Symbol == "1" && hiUnit.Symbol == "1":
		return rangeValue{value: loValue, unit: hiUnit}, rangeValue{value: hiValue, unit: hiUnit}, nil
	case loUnit.Symbol == "1":
		return rangeValue{value: loValue, unit: hiUnit}, rangeValue{value: hiValue, unit: hiUnit}, nil
	case hiUnit.Symbol == "1":
		return rangeValue{value: loValue, unit: loUnit}, rangeValue{value: hiValue, unit: loUnit}, nil
	case loUnit.Dim != hiUnit.Dim:
		return rangeValue{}, rangeValue{}, fmt.Errorf(
			"%w: %q (%s) and %q (%s)", ErrDimensionMismatch, loUnit.Symbol, loUnit.Dim, hiUnit.Symbol, hiUnit.Dim)
	}

	lo, err := exactConvert(loValue, loUnit, hiUnit, false)
	if err != nil {
		return rangeValue{}, rangeValue{}, err
	}
	return rangeValue{value: lo, unit: hiUnit}, rangeValue{value: hiValue, unit: hiUnit}, nil
}

// splitRange は範囲の区切り位置を探す。
func splitRange(text string) (lo, hi string, ok bool) {
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '–' || r == '—' {
			return strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+size:]), true
		}
		i += size
	}
	for i := 0; i < len(text); i++ {
		if text[i] != '-' || i == 0 || i == len(text)-1 {
			continue
		}
		lo, hi = strings.TrimSpace(text[:i]), strings.TrimSpace(text[i+1:])
		if _, _, err := ParseQuantityRat(lo); err != nil {
			continue
		}
		if _, _, err := ParseQuantityRat(hi); err != nil {
			continue
		}
		return lo, hi, true
	}
	return "", "", false
}

// WithUnit は単位を持たない測定値に単位を与える。表の列見出しにだけ単位が
// ある場合に使う。測定値にすでに単位があれば衝突として拒否する。
func WithUnit(m Measurement, unitText string) (Measurement, error) {
	if m.Unit.Symbol != "1" {
		return Measurement{}, fmt.Errorf("%w: %q already has unit %q", ErrConflictingUnit, m.Raw, m.Unit.Symbol)
	}
	u, err := Parse(unitText)
	if err != nil {
		return Measurement{}, err
	}
	m.Unit = u
	return m, nil
}
