package unit

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
)

var (
	// decimalPattern は符号・小数・指数表記からなる十進数の形。
	decimalPattern = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$`)
	// groupedPattern は 1〜3 桁から始まる 3 桁区切りの整数部。
	groupedPattern = regexp.MustCompile(`^\d{1,3}(,\d{3})+$`)
)

func isNumberChar(c byte) bool {
	return c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.' || c == ',' || c == 'e' || c == 'E'
}

// ParseValue は数値文字列を float64 として解釈する。
//
//	"1000", "+1000", "-1.5e-3"
//	"1,000", "1,234,567", "-1,234.56"
//
// カンマは整数部の 3 桁区切りに限る。空白・全角文字・16 進表記などは受け付けない。
func ParseValue(s string) (float64, error) {
	normalized, err := normalizeNumber(s)
	if err != nil {
		return 0, err
	}
	f, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %q: %v", ErrOutOfRange, s, err)
	}
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, fmt.Errorf("%w: %q", ErrOutOfRange, s)
	}
	if f == 0 && significandHasNonZeroDigit(normalized) {
		return 0, fmt.Errorf("%w: %q underflows", ErrOutOfRange, s)
	}
	return f, nil
}

// ParseValueRat は数値文字列を正確な有理数として解釈する。
//
// 十進の入力で 1 度も丸めずに変換したいときに使う。例えば "-40" を °C から
// K へ変換すると 233.15 になる。float64 の範囲を外れる入力は拒否する。
func ParseValueRat(s string) (*big.Rat, error) {
	normalized, err := normalizeNumber(s)
	if err != nil {
		return nil, err
	}
	v, ok := new(big.Rat).SetString(normalized)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrInvalidNumber, s)
	}
	f, _ := v.Float64()
	if math.IsInf(f, 0) {
		return nil, fmt.Errorf("%w: %q", ErrOutOfRange, s)
	}
	if f == 0 && v.Sign() != 0 {
		return nil, fmt.Errorf("%w: %q underflows", ErrOutOfRange, s)
	}
	return v, nil
}

// normalizeNumber は入力の文字種・桁区切り・十進数の形を検証し、カンマを除いた形を返す。
func normalizeNumber(s string) (string, error) {
	if s == "" {
		return "", fmt.Errorf("%w: empty input", ErrInvalidNumber)
	}
	for i := 0; i < len(s); i++ {
		if !isNumberChar(s[i]) {
			return "", fmt.Errorf("%w: %q", ErrInvalidNumber, s)
		}
	}

	normalized := s
	if strings.IndexByte(s, ',') >= 0 {
		if strings.ContainsAny(s, "eE") {
			return "", fmt.Errorf("%w: %q mixes digit grouping and exponent", ErrInvalidNumber, s)
		}
		ungrouped, err := stripGrouping(s)
		if err != nil {
			return "", err
		}
		normalized = ungrouped
	}
	if !decimalPattern.MatchString(normalized) {
		return "", fmt.Errorf("%w: %q", ErrInvalidNumber, s)
	}
	return normalized, nil
}

// stripGrouping は整数部の 3 桁区切りを検証してカンマを取り除く。
func stripGrouping(s string) (string, error) {
	body := s
	sign := ""
	if body[0] == '+' || body[0] == '-' {
		sign, body = body[:1], body[1:]
	}
	if body == "" {
		return "", fmt.Errorf("%w: %q", ErrInvalidNumber, s)
	}
	intPart, fracPart, hasFrac := body, "", false
	if idx := strings.IndexByte(body, '.'); idx >= 0 {
		intPart, fracPart, hasFrac = body[:idx], body[idx+1:], true
	}
	if !groupedPattern.MatchString(intPart) {
		return "", fmt.Errorf("%w: %q has invalid digit grouping", ErrInvalidNumber, s)
	}
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] < '0' || fracPart[i] > '9' {
			return "", fmt.Errorf("%w: %q", ErrInvalidNumber, s)
		}
	}
	out := sign + strings.ReplaceAll(intPart, ",", "")
	if hasFrac {
		out += "." + fracPart
	}
	return out, nil
}

// significandHasNonZeroDigit は指数部を除いた仮数部に非ゼロの数字があるかを返す。
func significandHasNonZeroDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == 'e' || c == 'E':
			return false
		case c >= '1' && c <= '9':
			return true
		}
	}
	return false
}

// FormatValue は CLI 表示用に数値を整形する。ゼロは常に "0"、指数は "e+6" "e-9" の形。
func FormatValue(v float64) string {
	if v == 0 {
		return "0"
	}
	s := strconv.FormatFloat(v, 'g', -1, 64)
	i := strings.IndexAny(s, "eE")
	if i < 0 {
		return s
	}
	exp, err := strconv.Atoi(s[i+1:])
	if err != nil {
		return s
	}
	sign := "+"
	if exp < 0 {
		sign, exp = "-", -exp
	}
	return s[:i] + "e" + sign + strconv.Itoa(exp)
}
