package main

import "testing"

func TestWinningMove(t *testing.T) {
	b, p, e := loadMoves("1,7,2,7,3,6")
	if e != nil {
		t.Fatal(e)
	}
	original := b
	c, _, e := bestMove(b, p, 4)
	if e != nil || c != 3 {
		t.Fatalf("%d %v", c, e)
	}
	if b != original {
		t.Fatal("mutated input")
	}
	next, _ := drop(b, c, p)
	if winner(next) != p {
		t.Fatal("not a win")
	}
}
func TestBlocksThreat(t *testing.T) {
	b, p, _ := loadMoves("1,4,1,4,2,4")
	c, _, e := bestMove(b, p, 3)
	if e != nil || c != 3 {
		t.Fatalf("%d %v", c, e)
	}
}
func TestInvalidHistory(t *testing.T) {
	for _, s := range []string{"0", "8", "x", "1,1,1,1,1,1,1", "1,7,2,7,3,6,4,5"} {
		if _, _, e := loadMoves(s); e == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
