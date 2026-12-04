package lexer

import "testing"

func TestScannerTokens(t *testing.T) {
	cases := []struct {
		src  string
		want []Token
	}{
		{
			src: "N/mm^2",
			want: []Token{
				{Kind: Symbol, Text: "N", Pos: 0},
				{Kind: Div, Text: "/", Pos: 1},
				{Kind: Symbol, Text: "mm", Pos: 2},
				{Kind: Pow, Text: "^", Pos: 4},
				{Kind: Integer, Text: "2", Value: 2, Pos: 5},
				{Kind: EOF, Pos: 6},
			},
		},
		{
			src: "s^-1",
			want: []Token{
				{Kind: Symbol, Text: "s", Pos: 0},
				{Kind: Pow, Text: "^", Pos: 1},
				{Kind: Integer, Text: "-1", Value: -1, Pos: 2},
				{Kind: EOF, Pos: 4},
			},
		},
		{
			src: "m^+3",
			want: []Token{
				{Kind: Symbol, Text: "m", Pos: 0},
				{Kind: Pow, Text: "^", Pos: 1},
				{Kind: Integer, Text: "+3", Value: 3, Pos: 2},
				{Kind: EOF, Pos: 4},
			},
		},
		{
			// "1" は指数の位置ではないので無次元の単位記号として読む。
			src: "1/K",
			want: []Token{
				{Kind: Symbol, Text: "1", Pos: 0},
				{Kind: Div, Text: "/", Pos: 1},
				{Kind: Symbol, Text: "K", Pos: 2},
				{Kind: EOF, Pos: 3},
			},
		},
		{
			src: "m**s",
			want: []Token{
				{Kind: Symbol, Text: "m", Pos: 0},
				{Kind: Mul, Text: "*", Pos: 1},
				{Kind: Mul, Text: "*", Pos: 2},
				{Kind: Symbol, Text: "s", Pos: 3},
				{Kind: EOF, Pos: 4},
			},
		},
		{
			src: "m^1.5",
			want: []Token{
				{Kind: Symbol, Text: "m", Pos: 0},
				{Kind: Pow, Text: "^", Pos: 1},
				{Kind: Integer, Text: "1", Value: 1, Pos: 2},
				{Kind: Number, Text: ".5", Pos: 3},
				{Kind: EOF, Pos: 5},
			},
		},
		{
			src: "m^",
			want: []Token{
				{Kind: Symbol, Text: "m", Pos: 0},
				{Kind: Pow, Text: "^", Pos: 1},
				{Kind: Invalid, Text: "", Pos: 2},
			},
		},
		{
			src: "t*mm/s^2",
			want: []Token{
				{Kind: Symbol, Text: "t", Pos: 0},
				{Kind: Mul, Text: "*", Pos: 1},
				{Kind: Symbol, Text: "mm", Pos: 2},
				{Kind: Div, Text: "/", Pos: 4},
				{Kind: Symbol, Text: "s", Pos: 5},
				{Kind: Pow, Text: "^", Pos: 6},
				{Kind: Integer, Text: "2", Value: 2, Pos: 7},
				{Kind: EOF, Pos: 8},
			},
		},
		{
			src: "(m/s)^2",
			want: []Token{
				{Kind: LParen, Text: "(", Pos: 0},
				{Kind: Symbol, Text: "m", Pos: 1},
				{Kind: Div, Text: "/", Pos: 2},
				{Kind: Symbol, Text: "s", Pos: 3},
				{Kind: RParen, Text: ")", Pos: 4},
				{Kind: Pow, Text: "^", Pos: 5},
				{Kind: Integer, Text: "2", Value: 2, Pos: 6},
				{Kind: EOF, Pos: 7},
			},
		},
		{
			// 指数が int に収まらない場合は Invalid として返す。
			src: "m^99999999999999999999",
			want: []Token{
				{Kind: Symbol, Text: "m", Pos: 0},
				{Kind: Pow, Text: "^", Pos: 1},
				{Kind: Invalid, Text: "99999999999999999999", Pos: 2},
			},
		},
		{
			// 数値と単位の連結。
			src: "1,000K",
			want: []Token{
				{Kind: Number, Text: "1,000", Pos: 0},
				{Kind: Symbol, Text: "K", Pos: 5},
				{Kind: EOF, Pos: 6},
			},
		},
		{
			src: "1.32MPa",
			want: []Token{
				{Kind: Number, Text: "1.32", Pos: 0},
				{Kind: Symbol, Text: "MPa", Pos: 4},
				{Kind: EOF, Pos: 7},
			},
		},
		{
			src: "-2.5e-3mm",
			want: []Token{
				{Kind: Number, Text: "-2.5e-3", Pos: 0},
				{Kind: Symbol, Text: "mm", Pos: 7},
				{Kind: EOF, Pos: 9},
			},
		},
		{
			// 直後が単位なら数値、"1" 単独や演算子の前は無次元の単位記号。
			src: "1K",
			want: []Token{
				{Kind: Number, Text: "1", Pos: 0},
				{Kind: Symbol, Text: "K", Pos: 1},
				{Kind: EOF, Pos: 2},
			},
		},
		{
			src: "1",
			want: []Token{
				{Kind: Symbol, Text: "1", Pos: 0},
				{Kind: EOF, Pos: 1},
			},
		},
		{
			// 空白は読み飛ばし、値と単位の区切りに使える。
			src: "1.32 MPa",
			want: []Token{
				{Kind: Number, Text: "1.32", Pos: 0},
				{Kind: Symbol, Text: "MPa", Pos: 5},
				{Kind: EOF, Pos: 8},
			},
		},
		{
			src: "2(kg*m/s^2)",
			want: []Token{
				{Kind: Number, Text: "2", Pos: 0},
				{Kind: LParen, Text: "(", Pos: 1},
				{Kind: Symbol, Text: "kg", Pos: 2},
				{Kind: Mul, Text: "*", Pos: 4},
				{Kind: Symbol, Text: "m", Pos: 5},
				{Kind: Div, Text: "/", Pos: 6},
				{Kind: Symbol, Text: "s", Pos: 7},
				{Kind: Pow, Text: "^", Pos: 8},
				{Kind: Integer, Text: "2", Value: 2, Pos: 9},
				{Kind: RParen, Text: ")", Pos: 10},
				{Kind: EOF, Pos: 11},
			},
		},
		{
			src:  "",
			want: []Token{{Kind: EOF, Pos: 0}},
		},
	}

	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			s := New(c.src)
			for i, want := range c.want {
				if got := s.Next(); got != want {
					t.Fatalf("token[%d] = %+v, want %+v", i, got, want)
				}
			}
		})
	}
}

func TestTokenDescribe(t *testing.T) {
	cases := []struct {
		tok  Token
		want string
	}{
		{Token{Kind: EOF}, "end of expression"},
		{Token{Kind: Invalid, Text: ""}, `invalid token ""`},
		{Token{Kind: Symbol, Text: "mm"}, `"mm"`},
		{Token{Kind: Mul, Text: "*"}, `"*"`},
		{Token{Kind: LParen, Text: "("}, `"("`},
		{Token{Kind: RParen, Text: ")"}, `")"`},
	}
	for _, c := range cases {
		if got := c.tok.Describe(); got != c.want {
			t.Fatalf("Describe(%+v) = %q, want %q", c.tok, got, c.want)
		}
	}
}
