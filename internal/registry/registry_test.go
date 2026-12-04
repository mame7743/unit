package registry

import (
	"math/big"
	"testing"

	"github.com/mame7743/unit/internal/dim"
)

func approx(t *testing.T, want float64, got *big.Rat) {
	t.Helper()
	f, _ := got.Float64()
	if f != want {
		t.Fatalf("scale = %v, want %v", f, want)
	}
}

func TestLookupBaseUnits(t *testing.T) {
	cases := []struct {
		symbol string
		dim    dim.Dim
		scale  float64
	}{
		{"m", dim.Dim{1, 0, 0, 0, 0, 0, 0}, 1},
		{"kg", dim.Dim{0, 1, 0, 0, 0, 0, 0}, 1},
		{"g", dim.Dim{0, 1, 0, 0, 0, 0, 0}, 1e-3},
		{"t", dim.Dim{0, 1, 0, 0, 0, 0, 0}, 1e3},
		{"mol", dim.Dim{0, 0, 0, 0, 0, 1, 0}, 1},
		{"%", dim.Dim{0, 0, 0, 0, 0, 0, 0}, 1e-2},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			r, ok := Lookup(c.symbol)
			if !ok {
				t.Fatalf("Lookup(%q) not found", c.symbol)
			}
			if r.Dim != c.dim {
				t.Fatalf("Dim = %v, want %v", r.Dim, c.dim)
			}
			approx(t, c.scale, r.Scale)
		})
	}
}

func TestLookupPrefixes(t *testing.T) {
	cases := []struct {
		symbol string
		scale  float64
	}{
		{"mm", 1e-3},
		{"km", 1e3},
		{"Qm", 1e30},
		{"qm", 1e-30},
		{"daPa", 10},
		{"µm", 1e-6},
		{"μm", 1e-6},
		{"MPa", 1e6},
	}
	for _, c := range cases {
		t.Run(c.symbol, func(t *testing.T) {
			r, ok := Lookup(c.symbol)
			if !ok {
				t.Fatalf("Lookup(%q) not found", c.symbol)
			}
			approx(t, c.scale, r.Scale)
		})
	}
}

// 完全一致を接頭語分解より優先する。mol は m + ol ではない。
func TestLookupExactMatchWins(t *testing.T) {
	amount := dim.Dim{0, 0, 0, 0, 0, 1, 0}
	if r, ok := Lookup("mol"); !ok || r.Dim != amount {
		t.Fatalf("Lookup(mol) = %+v, %v", r, ok)
	}
}

func TestLookupRejects(t *testing.T) {
	for _, symbol := range []string{"", "pa", "KPa", "foo", "kkg", "mkg", "kmm"} {
		if _, ok := Lookup(symbol); ok {
			t.Fatalf("Lookup(%q) found, want not found", symbol)
		}
	}
}

func TestLookupTemperature(t *testing.T) {
	celsius, ok := Lookup("°C")
	if !ok {
		t.Fatal("Lookup(°C) not found")
	}
	if !celsius.Absolute {
		t.Fatal("°C should be absolute")
	}
	offset, _ := celsius.Offset.Float64()
	if offset != 273.15 {
		t.Fatalf("offset = %v, want 273.15", offset)
	}
	delta, ok := Lookup("Δ°C")
	if !ok {
		t.Fatal("Lookup(Δ°C) not found")
	}
	if delta.Absolute || delta.Offset != nil {
		t.Fatalf("Δ°C = %+v, want a difference without offset", delta)
	}
}
