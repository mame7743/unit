package test

import (
	"errors"
	"math"
	"testing"

	"github.com/mame7743/unit"
)

var (
	dimNone     = unit.Dim{0, 0, 0, 0, 0, 0, 0}
	dimLength   = unit.Dim{1, 0, 0, 0, 0, 0, 0}
	dimMass     = unit.Dim{0, 1, 0, 0, 0, 0, 0}
	dimTime     = unit.Dim{0, 0, 1, 0, 0, 0, 0}
	dimCurrent  = unit.Dim{0, 0, 0, 1, 0, 0, 0}
	dimTemp     = unit.Dim{0, 0, 0, 0, 1, 0, 0}
	dimAmount   = unit.Dim{0, 0, 0, 0, 0, 1, 0}
	dimLuminous = unit.Dim{0, 0, 0, 0, 0, 0, 1}
	dimForce    = unit.Dim{1, 1, -2, 0, 0, 0, 0}
	dimPressure = unit.Dim{-1, 1, -2, 0, 0, 0, 0}
	dimEnergy   = unit.Dim{2, 1, -2, 0, 0, 0, 0}
	dimPower    = unit.Dim{2, 1, -3, 0, 0, 0, 0}
	dimFreq     = unit.Dim{0, 0, -1, 0, 0, 0, 0}
)

func mustParse(t *testing.T, s string) unit.Unit {
	t.Helper()
	u, err := unit.Parse(s)
	if err != nil {
		t.Fatalf("Parse(%q): unexpected error: %v", s, err)
	}
	return u
}

func approx(t *testing.T, want, got float64) {
	t.Helper()
	approxTol(t, want, got, 1e-12)
}

func approxTol(t *testing.T, want, got, tol float64) {
	t.Helper()
	if want == got {
		return
	}
	if math.IsNaN(got) || math.IsInf(got, 0) {
		t.Fatalf("want %v, got non-finite %v", want, got)
	}
	if want == 0 {
		if got != 0 {
			t.Fatalf("want 0, got %v", got)
		}
		return
	}
	if rel := math.Abs(got-want) / math.Abs(want); rel > tol {
		t.Fatalf("want %v, got %v (relative error %v)", want, got, rel)
	}
}

// U01: SI 基本単位 7 種の次元と倍率。
func TestU01BaseUnits(t *testing.T) {
	cases := []struct {
		symbol string
		dim    unit.Dim
	}{
		{"m", dimLength},
		{"kg", dimMass},
		{"s", dimTime},
		{"A", dimCurrent},
		{"K", dimTemp},
		{"mol", dimAmount},
		{"cd", dimLuminous},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			u := mustParse(t, c.symbol)
			if u.Dim != c.dim {
				t.Fatalf("Dim = %v, want %v", u.Dim, c.dim)
			}
			approx(t, 1, u.Scale)
		})
	}
}

// U02: 質量単位。kg に対する倍率。
func TestU02MassUnits(t *testing.T) {
	cases := []struct {
		symbol string
		scale  float64
	}{
		{"g", 1e-3},
		{"mg", 1e-6},
		{"kg", 1},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			u := mustParse(t, c.symbol)
			if u.Dim != dimMass {
				t.Fatalf("Dim = %v, want mass", u.Dim)
			}
			approx(t, c.scale, u.Scale)
		})
	}
}

// U03: 登録済み記号の完全一致を接頭語分解より優先する。
func TestU03ExactSymbolBeforePrefix(t *testing.T) {
	cases := []struct {
		symbol string
		dim    unit.Dim
		scale  float64
	}{
		{"m", dimLength, 1},
		{"mm", dimLength, 1e-3},
		{"ms", dimTime, 1e-3},
		{"mol", dimAmount, 1},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			u := mustParse(t, c.symbol)
			if u.Dim != c.dim {
				t.Fatalf("Dim = %v, want %v", u.Dim, c.dim)
			}
			approx(t, c.scale, u.Scale)
		})
	}
}

// U04: 圧力単位の接頭語。
func TestU04PressurePrefixes(t *testing.T) {
	cases := []struct {
		symbol string
		scale  float64
	}{
		{"Pa", 1},
		{"kPa", 1e3},
		{"MPa", 1e6},
		{"mPa", 1e-3},
		{"daPa", 10},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			u := mustParse(t, c.symbol)
			if u.Dim != dimPressure {
				t.Fatalf("Dim = %v, want pressure", u.Dim)
			}
			approx(t, c.scale, u.Scale)
		})
	}
}

// U05: マイクロ記号 µ とギリシャ文字 μ。
func TestU05MicroSign(t *testing.T) {
	for _, symbol := range []string{"µm", "μm"} {
		t.Run(symbol, func(t *testing.T) {
			u := mustParse(t, symbol)
			if u.Dim != dimLength {
				t.Fatalf("Dim = %v, want length", u.Dim)
			}
			approx(t, 1e-6, u.Scale)
		})
	}
}

// U06: 接頭語の重複と kg への接頭語を拒否する。
func TestU06RejectStackedPrefixes(t *testing.T) {
	for _, symbol := range []string{"kkg", "mkg", "kmm"} {
		t.Run(symbol, func(t *testing.T) {
			_, err := unit.Parse(symbol)
			if !errors.Is(err, unit.ErrUnknownUnit) {
				t.Fatalf("want ErrUnknownUnit, got %v", err)
			}
		})
	}
}

// U07: 大文字小文字の区別と未登録記号。
func TestU07RejectInvalidSymbols(t *testing.T) {
	for _, symbol := range []string{"pa", "KPa", "foo", ""} {
		t.Run(symbol, func(t *testing.T) {
			_, err := unit.Parse(symbol)
			if !errors.Is(err, unit.ErrUnknownUnit) {
				t.Fatalf("want ErrUnknownUnit, got %v", err)
			}
		})
	}
}

// U08: SI 組立単位の次元。
func TestU08DerivedUnits(t *testing.T) {
	cases := []struct {
		symbol string
		dim    unit.Dim
	}{
		{"N", dimForce},
		{"Pa", dimPressure},
		{"J", dimEnergy},
		{"W", dimPower},
		{"Hz", dimFreq},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			u := mustParse(t, c.symbol)
			if u.Dim != c.dim {
				t.Fatalf("Dim = %v, want %v", u.Dim, c.dim)
			}
		})
	}
}

// 接頭語の全表をデータ駆動で検証する。接頭語なしの m は倍率 1。
func TestPrefixTable(t *testing.T) {
	prefixes := []struct {
		symbol string
		exp    int
	}{
		{"Q", 30}, {"R", 27}, {"Y", 24}, {"Z", 21}, {"E", 18},
		{"P", 15}, {"T", 12}, {"G", 9}, {"M", 6}, {"k", 3},
		{"h", 2}, {"da", 1}, {"d", -1}, {"c", -2}, {"m", -3},
		{"µ", -6}, {"μ", -6}, {"n", -9}, {"p", -12}, {"f", -15},
		{"a", -18}, {"z", -21}, {"y", -24}, {"r", -27}, {"q", -30},
	}
	approx(t, 1, mustParse(t, "m").Scale)
	for _, p := range prefixes {
		t.Run(p.symbol, func(t *testing.T) {
			u := mustParse(t, p.symbol+"m")
			if u.Dim != dimLength {
				t.Fatalf("Dim = %v, want length", u.Dim)
			}
			approx(t, math.Pow10(p.exp), u.Scale)
		})
	}
}
