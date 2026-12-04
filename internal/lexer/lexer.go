// Package lexer は単位式を字句に分割する。
package lexer

import (
	"fmt"
	"strconv"
)

// Kind は単位式の字句の種類。
type Kind int

const (
	EOF     Kind = iota // 入力の終わり
	Symbol              // 単位記号（"m", "N/mm^2" の "N" など）
	Number              // 値の数値リテラル（"1,000K" の "1,000"）
	Integer             // 指数の整数（"^" の直後のみ）
	Mul                 // "*"
	Div                 // "/"
	Pow                 // "^"
	LParen              // "("
	RParen              // ")"
	Invalid             // 字句として成立しない入力
)

func (k Kind) String() string {
	switch k {
	case EOF:
		return "end of expression"
	case Symbol:
		return "unit symbol"
	case Number:
		return "number"
	case Integer:
		return "integer exponent"
	case Mul:
		return `"*"`
	case Div:
		return `"/"`
	case Pow:
		return `"^"`
	case LParen:
		return `"("`
	case RParen:
		return `")"`
	default:
		return "invalid token"
	}
}

// Token は Scanner が返す 1 つの字句。Pos は 0 始まりのバイト位置。
type Token struct {
	Kind  Kind
	Text  string
	Value int
	Pos   int
}

// Describe はエラーメッセージ用の字句の説明を返す。
func (t Token) Describe() string {
	switch t.Kind {
	case EOF:
		return "end of expression"
	case Invalid:
		return fmt.Sprintf("invalid token %q", t.Text)
	default:
		return fmt.Sprintf("%q", t.Text)
	}
}

// Scanner は単位式を字句に分割する。
//
// 単位記号・数値リテラル・演算子・括弧を返す。数値は "1,000K" や "1.32MPa" の
// ように単位と連結して書ける。数値の直後が単位の始まりなら Number、
// 演算子や終端なら無次元の単位記号 "1" として読むので、"1/K" と "1K" を
// 区別できる。"^" の直後だけは符号付き整数を指数として読む。
type Scanner struct {
	src            string
	pos            int
	expectExponent bool
}

// New は src を走査する Scanner を返す。
func New(src string) *Scanner { return &Scanner{src: src} }

// isDelimiter は単位記号を終わらせる文字を返す。
func isDelimiter(c byte) bool {
	switch c {
	case '*', '/', '^', '(', ')':
		return true
	}
	return false
}

// Next は次の字句を返す。
func (s *Scanner) Next() Token {
	s.skipSpaces()
	if s.expectExponent {
		s.expectExponent = false
		return s.scanInteger()
	}
	if s.pos >= len(s.src) {
		return Token{Kind: EOF, Pos: s.pos}
	}
	start := s.pos
	switch s.src[s.pos] {
	case '*':
		s.pos++
		return Token{Kind: Mul, Text: "*", Pos: start}
	case '/':
		s.pos++
		return Token{Kind: Div, Text: "/", Pos: start}
	case '^':
		s.pos++
		s.expectExponent = true
		return Token{Kind: Pow, Text: "^", Pos: start}
	case '(':
		s.pos++
		return Token{Kind: LParen, Text: "(", Pos: start}
	case ')':
		s.pos++
		return Token{Kind: RParen, Text: ")", Pos: start}
	}
	if tok, ok := s.scanNumber(); ok {
		return tok
	}
	for s.pos < len(s.src) && !isDelimiter(s.src[s.pos]) {
		s.pos++
	}
	return Token{Kind: Symbol, Text: s.src[start:s.pos], Pos: start}
}

func (s *Scanner) skipSpaces() {
	for s.pos < len(s.src) && s.src[s.pos] == ' ' {
		s.pos++
	}
}

// scanNumber は先頭の数値リテラルを読む。数値として始まらない場合は false を返す。
func (s *Scanner) scanNumber() (Token, bool) {
	start := s.pos
	if !canStartNumber(s.src, start) {
		return Token{}, false
	}
	for s.pos < len(s.src) && isNumberChar(s.src[s.pos]) {
		s.pos++
	}
	text := s.src[start:s.pos]
	// "1" 単独は無次元の単位記号。ただし "1K" のように単位が続く場合は数値。
	if text == "1" && s.unitFollows() {
		return Token{Kind: Symbol, Text: "1", Pos: start}, true
	}
	return Token{Kind: Number, Text: text, Pos: start}, true
}

// unitFollows は数値の直後が単位式の続きかを返す。空白は読み飛ばして判断する。
func (s *Scanner) unitFollows() bool {
	i := s.pos
	for i < len(s.src) && s.src[i] == ' ' {
		i++
	}
	if i >= len(s.src) {
		return true
	}
	switch s.src[i] {
	case '*', '/', '^', ')':
		return true
	}
	return false
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isNumberChar(c byte) bool {
	switch c {
	case '+', '-', '.', ',', 'e', 'E':
		return true
	}
	return isDigit(c)
}

// canStartNumber は i から数値リテラルが始まるかを返す。
func canStartNumber(src string, i int) bool {
	c := src[i]
	if isDigit(c) {
		return true
	}
	switch c {
	case '.':
		return i+1 < len(src) && isDigit(src[i+1])
	case '+', '-':
		if i+1 < len(src) && isDigit(src[i+1]) {
			return true
		}
		return i+2 < len(src) && src[i+1] == '.' && isDigit(src[i+2])
	}
	return false
}

// scanInteger は符号付き整数を読む。
func (s *Scanner) scanInteger() Token {
	s.skipSpaces()
	start := s.pos
	if s.pos < len(s.src) && (s.src[s.pos] == '+' || s.src[s.pos] == '-') {
		s.pos++
	}
	digits := s.pos
	for s.pos < len(s.src) && s.src[s.pos] >= '0' && s.src[s.pos] <= '9' {
		s.pos++
	}
	text := s.src[start:s.pos]
	if s.pos == digits {
		return Token{Kind: Invalid, Text: text, Pos: start}
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return Token{Kind: Invalid, Text: text, Pos: start}
	}
	return Token{Kind: Integer, Text: text, Value: n, Pos: start}
}
