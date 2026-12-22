package goldcmp

import "testing"

func TestCanonicalIgnoresLineEndings(t *testing.T) {
	cases := [][2]string{
		{"a\nb\n", "a\r\nb\r\n"},
		{"a\rb\r", "a\nb\n"},
		{"a\r\nb", "a\nb"},
		{"plain", "plain"},
	}
	for _, c := range cases {
		if !Equal(c[0], c[1]) {
			t.Fatalf("%q != %q after canonical form %q vs %q", c[0], c[1], Canonical(c[0]), Canonical(c[1]))
		}
	}
	if Canonical("a\r\nb\n") != "a\nb\n" {
		t.Fatalf("got %q", Canonical("a\r\nb\n"))
	}
	if Equal("a\nb", "a\nc") {
		t.Fatal("different text compared equal")
	}
}
