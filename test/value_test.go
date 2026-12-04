package test

import (
	"errors"
	"math/big"
	"testing"

	"github.com/mame7743/unit"
)

// V01–V14: 数値文字列の受理と拒否。
func TestParseValueAccepted(t *testing.T) {
	cases := []struct {
		input string
		want  float64
	}{
		// V01
		{"1000", 1000},
		{"1000.0", 1000},
		{"+1000", 1000},
		{"-1000", -1000},
		// V02
		{"1.0E6", 1e6},
		{"1e+6", 1e6},
		{"1E-6", 1e-6},
		{"-2.5e-3", -2.5e-3},
		// V03
		{"1,000", 1000},
		{"1,234,567", 1234567},
		{"-1,234.56", -1234.56},
		// V09
		{"0", 0},
		{"+0", 0},
		{"-0.0", 0},
		{"0e-6", 0},
		// V10
		{".5", 0.5},
		{"-.5", -0.5},
		{"1.", 1},
		{"0008", 8},
	}
	for _, c := range cases {
		t.Run(c.input, func(t *testing.T) {
			got, err := unit.ParseValue(c.input)
			if err != nil {
				t.Fatalf("ParseValue(%q): unexpected error: %v", c.input, err)
			}
			approx(t, c.want, got)
		})
	}
}

func TestParseValueRejected(t *testing.T) {
	cases := map[string][]string{
		"V04 invalid grouping":     {"1,00", "12,34,567", "1234,567", "1,,000", "1,000,"},
		"V05 comma as decimal":     {"1.234,56", "1,5"},
		"V06 malformed":            {"1E", "1E+", "1E2x", "1_000", ""},
		"V07 non-decimal literals": {"NaN", "Infinity", "-Infinity"},
		"V08 grouping+exponent":    {"1,000E3"},
		"V11 malformed decimal":    {".", "+.", "+", "--1", "1.2.3"},
		"V12 whitespace":           {" 1", "1 ", "1 000", "1\t000"},
		"V13 full-width/unicode":   {"１２３", "１，０００", "−1", "1\u202f000"},
		"V14 not decimal literal":  {"0x10", "0b10", "1/3", "2×10^3", "50%"},
	}
	for name, inputs := range cases {
		t.Run(name, func(t *testing.T) {
			for _, input := range inputs {
				if _, err := unit.ParseValue(input); !errors.Is(err, unit.ErrInvalidNumber) {
					t.Fatalf("ParseValue(%q): want ErrInvalidNumber, got %v", input, err)
				}
			}
		})
	}
}

// V09: ゼロは表示も "0" に正規化する。
func TestFormatValueZero(t *testing.T) {
	for _, input := range []string{"0", "+0", "-0.0", "0e-6"} {
		v, err := unit.ParseValue(input)
		if err != nil {
			t.Fatalf("ParseValue(%q): %v", input, err)
		}
		if got := unit.FormatValue(v); got != "0" {
			t.Fatalf("FormatValue(%q) = %q, want %q", input, got, "0")
		}
	}
}

// ParseValueRat は十進の入力を正確な有理数として返す。
func TestParseValueRat(t *testing.T) {
	v, err := unit.ParseValueRat("1,234.56")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	if want := big.NewRat(123456, 100); v.Cmp(want) != 0 {
		t.Fatalf("ParseValueRat(1,234.56) = %s, want %s", v.RatString(), want.RatString())
	}

	for _, input := range []string{"1,00", "1e400", "1e-400", "1E+", ""} {
		if _, err := unit.ParseValueRat(input); err == nil {
			t.Fatalf("ParseValueRat(%q) succeeded, want error", input)
		}
	}
}

// 十進の入力は変換の最後の丸めまで正確に保たれる。
func TestConvertRatExactDecimal(t *testing.T) {
	celsius, err := unit.ParseValueRat("-40")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	kelvin, err := unit.ConvertRat(celsius, "°C", "K")
	if err != nil {
		t.Fatalf("ConvertRat: %v", err)
	}
	if got := unit.FormatValue(kelvin); got != "233.15" {
		t.Fatalf("FormatValue = %q, want %q", got, "233.15")
	}

	ppm, err := unit.ParseValueRat("500")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	percent, err := unit.ConvertRat(ppm, "ppm", "%")
	if err != nil {
		t.Fatalf("ConvertRat: %v", err)
	}
	if got := unit.FormatValue(percent); got != "0.05" {
		t.Fatalf("FormatValue = %q, want %q", got, "0.05")
	}

	quetta, err := unit.ParseValueRat("1e300")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	ronna, err := unit.ConvertRat(quetta, "Qm", "Rm")
	if err != nil {
		t.Fatalf("ConvertRat: %v", err)
	}
	if got := unit.FormatValue(ronna); got != "1e+303" {
		t.Fatalf("FormatValue = %q, want %q", got, "1e+303")
	}

	tiny, err := unit.ParseValueRat("1e-320")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	if _, err := unit.ConvertRat(tiny, "qm", "Qm"); !errors.Is(err, unit.ErrOutOfRange) {
		t.Fatalf("want ErrOutOfRange, got %v", err)
	}

	ratio, err := unit.ParseValueRat("20")
	if err != nil {
		t.Fatalf("ParseValueRat: %v", err)
	}
	if _, err := unit.ConvertRat(ratio, "°C", "ΔK"); err == nil {
		t.Fatal("ConvertRat(°C -> ΔK) succeeded, want error")
	}
}

// V15: 入力の桁あふれ。
func TestV15InputOverflow(t *testing.T) {
	if _, err := unit.ParseValue("1e308"); err != nil {
		t.Fatalf("ParseValue(1e308): unexpected error: %v", err)
	}
	if _, err := unit.ParseValue("1e309"); err == nil {
		t.Fatal("ParseValue(1e309) succeeded, want range error")
	}
}

// V16: 非正規化数は受理し、非ゼロがゼロに丸められる入力は拒否する。
func TestV16InputUnderflow(t *testing.T) {
	got, err := unit.ParseValue("1e-320")
	if err != nil {
		t.Fatalf("ParseValue(1e-320): unexpected error: %v", err)
	}
	approx(t, 1e-320, got)

	if _, err := unit.ParseValue("1e-400"); err == nil {
		t.Fatal("ParseValue(1e-400) succeeded, want range error")
	}
	zero, err := unit.ParseValue("0e-400")
	if err != nil {
		t.Fatalf("ParseValue(0e-400): unexpected error: %v", err)
	}
	if zero != 0 {
		t.Fatalf("ParseValue(0e-400) = %v, want 0", zero)
	}
}

// V17–V19: 変換結果の範囲と、中間計算での桁あふれ回避。
func TestConvertRange(t *testing.T) {
	if _, err := unit.Convert(1e308, "km", "m"); !errors.Is(err, unit.ErrOutOfRange) {
		t.Fatalf("1e308 km -> m: want ErrOutOfRange, got %v", err)
	}
	// 1e-320 は非正規化数で有効桁が少ないため、相対許容誤差を広げて比較する。
	approxTol(t, 1e-260, mustConvert(t, 1e-320, "Qm", "qm"), 1e-4)

	if _, err := unit.Convert(1e-320, "qm", "Qm"); !errors.Is(err, unit.ErrOutOfRange) {
		t.Fatalf("1e-320 qm -> Qm: want ErrOutOfRange, got %v", err)
	}

	approx(t, 1e303, mustConvert(t, 1e300, "Qm", "Rm"))
	approx(t, 1e-303, mustConvert(t, 1e-300, "qm", "rm"))
}

// V20: 浮動小数点の丸め境界。
func TestV20FloatPrecision(t *testing.T) {
	approx(t, 300, mustConvert(t, 0.3, "m", "mm"))

	// 9007199254740993 は binary64 で表現できず、最も近い値に丸められる。
	got := mustConvert(t, 9007199254740993, "m", "m")
	if unit.FormatValue(got) != "9.007199254740992e+15" {
		t.Fatalf("FormatValue = %q, want rounded binary64 value", unit.FormatValue(got))
	}
}
