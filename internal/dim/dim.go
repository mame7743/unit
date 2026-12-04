// Package dim は SI 基本単位の指数ベクトルを扱う。
package dim

import (
	"fmt"
	"strings"
)

// Dim は 7 つの SI 基本単位の指数を表す。
// 添字は順に 長さ L, 質量 M, 時間 T, 電流 I, 熱力学温度 Θ, 物質量 N, 光度 J。
type Dim [7]int

var symbols = [7]string{"L", "M", "T", "I", "Θ", "N", "J"}

// 基本次元。
var (
	None        = Dim{0, 0, 0, 0, 0, 0, 0}
	Length      = Dim{1, 0, 0, 0, 0, 0, 0}
	Mass        = Dim{0, 1, 0, 0, 0, 0, 0}
	Time        = Dim{0, 0, 1, 0, 0, 0, 0}
	Current     = Dim{0, 0, 0, 1, 0, 0, 0}
	Temperature = Dim{0, 0, 0, 0, 1, 0, 0}
	Amount      = Dim{0, 0, 0, 0, 0, 1, 0}
	Luminous    = Dim{0, 0, 0, 0, 0, 0, 1}
)

// SI 組立単位に対応する次元。
var (
	Force     = Dim{1, 1, -2, 0, 0, 0, 0}
	Pressure  = Dim{-1, 1, -2, 0, 0, 0, 0}
	Energy    = Dim{2, 1, -2, 0, 0, 0, 0}
	Power     = Dim{2, 1, -3, 0, 0, 0, 0}
	Frequency = Dim{0, 0, -1, 0, 0, 0, 0}
)

// Add は 2 つの次元の積を返す。
func (d Dim) Add(o Dim) Dim {
	var r Dim
	for i := range d {
		r[i] = d[i] + o[i]
	}
	return r
}

// Sub は 2 つの次元の商を返す。
func (d Dim) Sub(o Dim) Dim {
	var r Dim
	for i := range d {
		r[i] = d[i] - o[i]
	}
	return r
}

// Scaled は次元の累乗を返す。
func (d Dim) Scaled(n int) Dim {
	var r Dim
	for i := range d {
		r[i] = d[i] * n
	}
	return r
}

// String は次元を "L*M^-1*T^-2" のような形で返す。
func (d Dim) String() string {
	var parts []string
	for i, e := range d {
		switch e {
		case 0:
		case 1:
			parts = append(parts, symbols[i])
		default:
			parts = append(parts, fmt.Sprintf("%s^%d", symbols[i], e))
		}
	}
	if len(parts) == 0 {
		return "1"
	}
	return strings.Join(parts, "*")
}
