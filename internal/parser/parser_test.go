package parser

import (
	"errors"
	"strings"
	"testing"
)

func TestParseFactors(t *testing.T) {
	cases := []struct {
		src  string
		want []Factor
	}{
		{"m", []Factor{{Symbol: "m", Exp: 1, Divide: false, Pos: 0}}},
		{
			"N/mm^2",
			[]Factor{
				{Symbol: "N", Exp: 1, Divide: false, Pos: 0},
				{Symbol: "mm", Exp: 2, Divide: true, Pos: 2},
			},
		},
		{
			"t*mm/s^2",
			[]Factor{
				{Symbol: "t", Exp: 1, Divide: false, Pos: 0},
				{Symbol: "mm", Exp: 1, Divide: false, Pos: 2},
				{Symbol: "s", Exp: 2, Divide: true, Pos: 5},
			},
		},
		{
			"s^-1",
			[]Factor{{Symbol: "s", Exp: -1, Divide: false, Pos: 0}},
		},
		{
			"1/Δ°C",
			[]Factor{
				{Symbol: "1", Exp: 1, Divide: false, Pos: 0},
				{Symbol: "Δ°C", Exp: 1, Divide: true, Pos: 2},
			},
		},
		{
			// 括弧は外側の "/" を中の因子へ配る。
			"kg/(m*s^2)",
			[]Factor{
				{Symbol: "kg", Exp: 1, Divide: false, Pos: 0},
				{Symbol: "m", Exp: 1, Divide: true, Pos: 4},
				{Symbol: "s", Exp: 2, Divide: true, Pos: 6},
			},
		},
		{
			// 括弧の指数は中の因子へ掛かる。
			"(m/s)^2",
			[]Factor{
				{Symbol: "m", Exp: 2, Divide: false, Pos: 1},
				{Symbol: "s", Exp: 2, Divide: true, Pos: 3},
			},
		},
		{
			// "/" の入れ子は打ち消し合う。外側の 1 と括弧内の 1 は別の因子のまま残る。
			"1/(1/s)",
			[]Factor{
				{Symbol: "1", Exp: 1, Divide: false, Pos: 0},
				{Symbol: "1", Exp: 1, Divide: true, Pos: 3},
				{Symbol: "s", Exp: 1, Divide: false, Pos: 5},
			},
		},
	}

	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			e, err := Parse(c.src)
			if err != nil {
				t.Fatalf("Parse(%q): %v", c.src, err)
			}
			if e.Source != c.src {
				t.Fatalf("Source = %q, want %q", e.Source, c.src)
			}
			if len(e.Factors) != len(c.want) {
				t.Fatalf("Factors = %+v, want %+v", e.Factors, c.want)
			}
			for i := range c.want {
				if e.Factors[i] != c.want[i] {
					t.Fatalf("Factor[%d] = %+v, want %+v", i, e.Factors[i], c.want[i])
				}
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		src      string
		position int // 0 始まり。負なら位置を持たない。
		message  string
	}{
		{"", -1, "empty input"},
		{"m/", 2, "unexpected end of expression"},
		{"m**s", 2, `unexpected "*"`},
		{"m^", 2, `"m" needs an integer exponent`},
		{"m^1.5", 3, `unexpected ".5"`},
		{"*m", 0, `unexpected "*"`},
		{"(m", 0, "unclosed parenthesis"},
		{"m)", 1, `unexpected ")"`},
		{"m/()", 2, "empty parenthesis"},
		{"()", 0, "empty parenthesis"},
		{"(m)^", 4, "parenthesized group needs an integer exponent"},
		{"m^99999999999999999999", 2, `"m" has an invalid exponent "99999999999999999999"`},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := Parse(c.src)
			if err == nil {
				t.Fatalf("Parse(%q) succeeded, want error", c.src)
			}
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("error type = %T, want *parser.Error", err)
			}
			if perr.Pos != c.position {
				t.Fatalf("Pos = %d, want %d", perr.Pos, c.position)
			}
			if perr.Message != c.message {
				t.Fatalf("Message = %q, want %q", perr.Message, c.message)
			}
		})
	}
}

func TestErrorMessageIncludesPosition(t *testing.T) {
	_, err := Parse("m^1.5")
	want := `unexpected ".5" at position 4`
	if err == nil || err.Error() != want {
		t.Fatalf("error = %v, want %q", err, want)
	}
	_, err = Parse("")
	if err == nil || err.Error() != "empty input" {
		t.Fatalf("error = %v, want %q", err, "empty input")
	}
}

func TestParseQuantity(t *testing.T) {
	cases := []struct {
		src   string
		value string
		unit  string
	}{
		{"1,000K", "1,000", "K"},
		{"1.32MPa", "1.32", "MPa"},
		{"210GPa", "210", "GPa"},
		{"-2.5e-3mm", "-2.5e-3", "mm"},
		{"1 N/mm^2", "1", "N/mm^2"},
		{"2(kg*m/s^2)", "2", "(kg*m/s^2)"},
		{"1/K", "", "1/K"},
		{"1", "", "1"},
		{"1000", "1000", ""},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			q, err := ParseQuantity(c.src)
			if err != nil {
				t.Fatalf("ParseQuantity(%q): %v", c.src, err)
			}
			if q.Value != c.value {
				t.Fatalf("Value = %q, want %q", q.Value, c.value)
			}
			if q.Unit.Source != c.unit {
				t.Fatalf("Unit.Source = %q, want %q", q.Unit.Source, c.unit)
			}
		})
	}
}

func TestParseQuantityErrors(t *testing.T) {
	cases := []struct {
		src     string
		message string
	}{
		{"", "empty input"},
		{"1 000K", `unexpected "000" after the value`},
		{"1,000/", `unexpected "/" after the value`},
		{"1/K)", `unexpected ")"`},
	}
	for _, c := range cases {
		t.Run(c.src, func(t *testing.T) {
			_, err := ParseQuantity(c.src)
			if err == nil {
				t.Fatalf("ParseQuantity(%q) succeeded, want error", c.src)
			}
			var perr *Error
			if !errors.As(err, &perr) {
				t.Fatalf("error type = %T, want *parser.Error", err)
			}
			if !strings.Contains(perr.Message, c.message) {
				t.Fatalf("Message = %q, want it to contain %q", perr.Message, c.message)
			}
		})
	}
}
