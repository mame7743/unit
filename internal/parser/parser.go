// Package parser は単位式の構文を解析して構文木を返す。
package parser

import (
	"fmt"

	"github.com/mame7743/unit/internal/lexer"
)

// Factor は単位式の 1 要素。Divide は "/" の後ろに現れたかどうか。
type Factor struct {
	Symbol string
	Exp    int
	Divide bool
	Pos    int
}

// Expr は "*" と "/" でつないだ単位式の構文木。
// 括弧は展開され、各 Factor の Divide に反映される。
type Expr struct {
	Source  string
	Factors []Factor
}

// Quantity は "1,000K" や "1.32MPa" のように値と単位を連結した式。
// Value は数値リテラルで、値が書かれていなければ空。Unit.Factors が空なら無次元。
type Quantity struct {
	Source string
	Value  string
	Unit   *Expr
}

// Error は構文エラー。Pos は 0 始まりのバイト位置で、負なら位置を持たない。
type Error struct {
	Pos     int
	Message string
}

func (e *Error) Error() string {
	if e.Pos < 0 {
		return e.Message
	}
	return fmt.Sprintf("%s at position %d", e.Message, e.Pos+1)
}

// grammar は次の文法を再帰下降で解析する。
//
//	quantity := NUMBER? product
//	product  := factor (("*" | "/") factor)*
//	factor   := primary ("^" INTEGER)?
//	primary  := SYMBOL | "(" product ")"
func Parse(src string) (*Expr, error) {
	src = lexer.Normalize(src)
	if src == "" {
		return nil, &Error{Pos: -1, Message: "empty input"}
	}
	p := &scannerParser{scanner: lexer.New(src)}
	p.advance()

	factors, err := p.parseProduct(false)
	if err != nil {
		return nil, err
	}
	if p.tok.Kind != lexer.EOF {
		return nil, unexpected(p.tok)
	}
	return &Expr{Source: src, Factors: factors}, nil
}

// ParseQuantity は値と単位が連結された式を解析する。
//
//	"1,000K"  -> Value "1,000", Unit "K"
//	"1.32MPa" -> Value "1.32",  Unit "MPa"
//	"1/K"     -> Value "",      Unit "1/K"
//
// 数値の検証（桁区切りや指数）は呼び出し側で Value を解釈して行う。
func ParseQuantity(src string) (*Quantity, error) {
	src = lexer.Normalize(src)
	if src == "" {
		return nil, &Error{Pos: -1, Message: "empty input"}
	}
	p := &scannerParser{scanner: lexer.New(src)}
	p.advance()

	q := &Quantity{Source: src}
	unitStart := 0
	if p.tok.Kind == lexer.Number {
		q.Value = p.tok.Text
		p.advance()
		switch p.tok.Kind {
		case lexer.EOF:
		case lexer.Symbol, lexer.LParen:
			// 空白を挟んだ場合も、単位の先頭からを Symbol にする。
			unitStart = p.tok.Pos
		default:
			return nil, &Error{
				Pos:     p.tok.Pos,
				Message: fmt.Sprintf("unexpected %s after the value", p.tok.Describe()),
			}
		}
	}
	if p.tok.Kind == lexer.EOF {
		q.Unit = &Expr{Source: ""}
		return q, nil
	}

	factors, err := p.parseProduct(false)
	if err != nil {
		return nil, err
	}
	if p.tok.Kind != lexer.EOF {
		return nil, unexpected(p.tok)
	}
	q.Unit = &Expr{Source: src[unitStart:], Factors: factors}
	return q, nil
}

type scannerParser struct {
	scanner *lexer.Scanner
	tok     lexer.Token
}

func (p *scannerParser) advance() { p.tok = p.scanner.Next() }

// parseProduct は ")" か EOF までを読み、因子を並べて返す。
func (p *scannerParser) parseProduct(divide bool) ([]Factor, error) {
	var factors []Factor
	for {
		fs, err := p.parseFactor(divide)
		if err != nil {
			return nil, err
		}
		factors = append(factors, fs...)

		switch p.tok.Kind {
		case lexer.Mul:
			divide = false
		case lexer.Div:
			divide = true
		case lexer.EOF, lexer.RParen:
			return factors, nil
		default:
			return nil, unexpected(p.tok)
		}
		p.advance()
	}
}

// parseFactor は単位記号か括弧を 1 つ読み、因子の並びを返す。
// 括弧の中の因子は外側の "/" と指数を反映して展開する。
func (p *scannerParser) parseFactor(divide bool) ([]Factor, error) {
	if p.tok.Kind == lexer.Symbol {
		f := Factor{Symbol: p.tok.Text, Exp: 1, Divide: divide, Pos: p.tok.Pos}
		p.advance()
		if p.tok.Kind != lexer.Pow {
			return []Factor{f}, nil
		}
		exp, err := p.parseExponent(fmt.Sprintf("%q", f.Symbol))
		if err != nil {
			return nil, err
		}
		f.Exp = exp
		return []Factor{f}, nil
	}

	if p.tok.Kind != lexer.LParen {
		return nil, unexpected(p.tok)
	}
	open := p.tok
	p.advance()
	if p.tok.Kind == lexer.RParen {
		return nil, &Error{Pos: open.Pos, Message: "empty parenthesis"}
	}
	inner, err := p.parseProduct(false)
	if err != nil {
		return nil, err
	}
	if p.tok.Kind != lexer.RParen {
		return nil, &Error{Pos: open.Pos, Message: "unclosed parenthesis"}
	}
	p.advance()

	exp := 1
	if p.tok.Kind == lexer.Pow {
		exp, err = p.parseExponent("parenthesized group")
		if err != nil {
			return nil, err
		}
	}
	for i := range inner {
		inner[i].Exp *= exp
		// "/" の入れ子は打ち消し合う（1/(1/s) は s）。
		inner[i].Divide = inner[i].Divide != divide
	}
	return inner, nil
}

// parseExponent は "^" の後ろの整数指数を読む。
func (p *scannerParser) parseExponent(subject string) (int, error) {
	p.advance()
	if p.tok.Kind != lexer.Integer {
		message := fmt.Sprintf("%s needs an integer exponent", subject)
		if p.tok.Kind == lexer.Invalid && p.tok.Text != "" {
			// 桁あふれなどで整数として読めなかった場合。
			message = fmt.Sprintf("%s has an invalid exponent %q", subject, p.tok.Text)
		}
		return 0, &Error{Pos: p.tok.Pos, Message: message}
	}
	exp := p.tok.Value
	p.advance()
	return exp, nil
}

// unexpected は構文エラーを、位置と見つかった字句つきで組み立てる。
func unexpected(t lexer.Token) error {
	return &Error{Pos: t.Pos, Message: fmt.Sprintf("unexpected %s", t.Describe())}
}
