package dim

import "testing"

func TestDimArithmetic(t *testing.T) {
	length := Dim{1, 0, 0, 0, 0, 0, 0}
	time := Dim{0, 0, 1, 0, 0, 0, 0}

	if got := length.Add(length); got != (Dim{2, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("Add = %v", got)
	}
	if got := length.Sub(time); got != (Dim{1, 0, -1, 0, 0, 0, 0}) {
		t.Fatalf("Sub = %v", got)
	}
	if got := length.Scaled(3); got != (Dim{3, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("Scaled = %v", got)
	}
	if got := length.Scaled(-2); got != (Dim{-2, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("Scaled(-2) = %v", got)
	}
}

func TestDimString(t *testing.T) {
	cases := []struct {
		dim  Dim
		want string
	}{
		{Dim{0, 0, 0, 0, 0, 0, 0}, "1"},
		{Dim{1, 1, -2, 0, 0, 0, 0}, "L*M*T^-2"},
		{Dim{-1, 1, -2, 0, 0, 0, 0}, "L^-1*M*T^-2"},
		{Dim{0, 0, 0, 0, 2, 0, 0}, "Θ^2"},
	}
	for _, c := range cases {
		if got := c.dim.String(); got != c.want {
			t.Fatalf("String(%v) = %q, want %q", c.dim, got, c.want)
		}
	}
}
