// Package registry は単位記号と SI 接頭語の対応表を持つ。
package registry

import (
	"math/big"
	"strings"

	"github.com/mame7743/unit/internal/dim"
)

// Resolved は記号を接頭語まで解決した結果。
type Resolved struct {
	Dim      dim.Dim
	Scale    *big.Rat
	Offset   *big.Rat
	Absolute bool
}

// def は登録した単位記号の定義。
type def struct {
	dim        dim.Dim
	scale      *big.Rat
	offset     *big.Rat
	absolute   bool
	prefixable bool
}

// units は完全一致で判定する単位記号。kg や t は接頭語を付けられない。
var units = map[string]def{
	"m":   {dim: dim.Length, scale: rat("1"), prefixable: true},
	"g":   {dim: dim.Mass, scale: rat("1e-3"), prefixable: true},
	"kg":  {dim: dim.Mass, scale: rat("1")},
	"t":   {dim: dim.Mass, scale: rat("1e3")},
	"s":   {dim: dim.Time, scale: rat("1"), prefixable: true},
	"A":   {dim: dim.Current, scale: rat("1"), prefixable: true},
	"K":   {dim: dim.Temperature, scale: rat("1"), absolute: true, prefixable: true},
	"ΔK":  {dim: dim.Temperature, scale: rat("1")},
	"°C":  {dim: dim.Temperature, scale: rat("1"), offset: rat("273.15"), absolute: true},
	"Δ°C": {dim: dim.Temperature, scale: rat("1")},
	"mol": {dim: dim.Amount, scale: rat("1"), prefixable: true},
	"cd":  {dim: dim.Luminous, scale: rat("1"), prefixable: true},
	"N":   {dim: dim.Force, scale: rat("1"), prefixable: true},
	"Pa":  {dim: dim.Pressure, scale: rat("1"), prefixable: true},
	"J":   {dim: dim.Energy, scale: rat("1"), prefixable: true},
	"W":   {dim: dim.Power, scale: rat("1"), prefixable: true},
	"Hz":  {dim: dim.Frequency, scale: rat("1"), prefixable: true},
	"1":   {dim: dim.None, scale: rat("1")},
	"%":   {dim: dim.None, scale: rat("1e-2")},
	"ppm": {dim: dim.None, scale: rat("1e-6")},
	"ppb": {dim: dim.None, scale: rat("1e-9")},
}

// prefix は SI 接頭語と 10 の指数。長い記号を先に試すため da を先頭に置く。
type prefix struct {
	symbol string
	exp    int
}

var prefixes = []prefix{
	{"da", 1},
	{"Q", 30}, {"R", 27}, {"Y", 24}, {"Z", 21}, {"E", 18},
	{"P", 15}, {"T", 12}, {"G", 9}, {"M", 6}, {"k", 3},
	{"h", 2}, {"d", -1}, {"c", -2}, {"m", -3},
	{"µ", -6}, {"μ", -6}, {"n", -9}, {"p", -12}, {"f", -15},
	{"a", -18}, {"z", -21}, {"y", -24}, {"r", -27}, {"q", -30},
}

// prefixScale は接頭語の正確な 10 の累乗。
var prefixScale = func() map[string]*big.Rat {
	m := make(map[string]*big.Rat, len(prefixes))
	for _, p := range prefixes {
		r := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(p.exp))), nil))
		if p.exp < 0 {
			r.Inv(r)
		}
		m[p.symbol] = r
	}
	return m
}()

// Lookup は記号を解決する。完全一致を先に試し、次に接頭語 1 つだけを許す。
// prefixes は 2 文字の da を先頭に置いているため、長い接頭語が優先される。
func Lookup(symbol string) (Resolved, bool) {
	if d, ok := units[symbol]; ok {
		return Resolved{Dim: d.dim, Scale: d.scale, Offset: d.offset, Absolute: d.absolute}, true
	}
	for _, p := range prefixes {
		rest, ok := strings.CutPrefix(symbol, p.symbol)
		if !ok || rest == "" {
			continue
		}
		d, ok := units[rest]
		if !ok || !d.prefixable {
			continue
		}
		scale := new(big.Rat).Mul(d.scale, prefixScale[p.symbol])
		return Resolved{Dim: d.dim, Scale: scale, Absolute: d.absolute}, true
	}
	return Resolved{}, false
}

// rat は正確な十進の有理数を返す。定義済みのリテラルにのみ使う。
func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("registry: invalid internal ratio " + s)
	}
	return r
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
