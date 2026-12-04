package lexer

import "strings"

// superscript は上付き文字を指数の数字に変換する対応表。
var superscript = map[rune]rune{
	'⁰': '0', '¹': '1', '²': '2', '³': '3', '⁴': '4',
	'⁵': '5', '⁶': '6', '⁷': '7', '⁸': '8', '⁹': '9',
	'⁻': '-', '⁺': '+',
}

// Normalize はデータシートで使われる Unicode 表記を ASCII の単位式に直す。
//
//	"N/mm²"   -> "N/mm^2"
//	"kg·m⁻³"  -> "kg*m^-3"
//	"−40 °C"  -> "-40 °C"
//
// 中黒・点・× は積、上付きの連なりは整数指数、Unicode マイナスは "-" になる。
// 範囲を表す en dash（–）は変更しない。
func Normalize(src string) string {
	var b strings.Builder
	b.Grow(len(src))
	var sup []rune
	flush := func() {
		if len(sup) == 0 {
			return
		}
		b.WriteByte('^')
		for _, r := range sup {
			b.WriteRune(r)
		}
		sup = sup[:0]
	}
	for _, r := range src {
		if s, ok := superscript[r]; ok {
			sup = append(sup, s)
			continue
		}
		flush()
		switch r {
		case '·', '⋅', '∙', '×':
			b.WriteByte('*')
		case '−':
			b.WriteByte('-')
		default:
			b.WriteRune(r)
		}
	}
	flush()
	return b.String()
}
