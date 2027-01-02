package main

import "testing"

func TestBreaker(t *testing.T) {
	n := 0
	p := Provider(func(int, string, int) bool { n++; return false }).guarded()
	for i := 0; i < 8; i++ {
		p(1, "alice", 3)
	}
	if n != 4 {
		t.Fatal(n)
	}
}
func TestOpaque(t *testing.T) {
	for _, s := range []string{"", "a/b", "u@example.com", "a\n"} {
		if valid.MatchString(s) {
			t.Fatal(s)
		}
	}
}
