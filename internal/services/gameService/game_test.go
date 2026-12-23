package gameService

import (
	"errors"
	"strings"
	"testing"
)

func testGame() *Game {
	g := &Game{ID: "game-1", Player: "ilya", Cells: make([]Cell, Size*Size), Status: StatusPlaying}
	g.Cells[0].Ore = true
	g.Cells[1].Ore = true
	g.Cells[8].Ore = true
	return g
}

func TestNewGame(t *testing.T) {
	g, err := NewGame(" ilya ")
	if err != nil {
		t.Fatal(err)
	}
	if g.Player != "ilya" || g.ID == "" || g.Status != StatusPlaying || len(g.Cells) != 9 {
		t.Fatalf("bad game: %+v", g)
	}
	n := 0
	for _, c := range g.Cells {
		if c.Ore {
			n++
		}
		if c.Open {
			t.Fatal("open cell")
		}
	}
	if n != 3 {
		t.Fatalf("ore = %d", n)
	}
	other, err := NewGame("ilya")
	if err != nil || other.ID == g.ID {
		t.Fatal("bad id")
	}
	for _, name := range []string{"", "  ", strings.Repeat("я", 51)} {
		if _, err := NewGame(name); !errors.Is(err, InvalidPlayer) {
			t.Fatalf("bad name error: %v", err)
		}
	}
}

func TestDigWin(t *testing.T) {
	g := testGame()
	if err := g.Dig(0, 0); err != nil {
		t.Fatal(err)
	}
	if g.Moves != 1 || g.Ore != 1 || g.Status != StatusPlaying {
		t.Fatal("bad first move")
	}
	if err := g.Dig(1, 0); err != nil {
		t.Fatal(err)
	}
	if g.Moves != 2 || g.Ore != 2 || g.Status != StatusWon {
		t.Fatal("expected win")
	}
	if err := g.Dig(2, 0); !errors.Is(err, GameOver) {
		t.Fatal(err)
	}
}

func TestDigLose(t *testing.T) {
	g := testGame()
	for _, i := range []int{2, 3, 4, 5, 6} {
		if err := g.Dig(i%Size, i/Size); err != nil {
			t.Fatal(err)
		}
	}
	if g.Moves != MaxMoves || g.Ore != 0 || g.Status != StatusLost {
		t.Fatal("expected loss")
	}
}

func TestDigLastMoveWin(t *testing.T) {
	g := testGame()
	for _, i := range []int{0, 2, 3, 4, 1} {
		if err := g.Dig(i%Size, i/Size); err != nil {
			t.Fatal(err)
		}
	}
	if g.Status != StatusWon || g.Moves != 5 {
		t.Fatal("last move must win")
	}
}

func TestDigInvalid(t *testing.T) {
	g := testGame()
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {3, 0}, {0, 3}} {
		if err := g.Dig(p[0], p[1]); !errors.Is(err, InvalidCell) {
			t.Fatal(err)
		}
	}
	if err := g.Dig(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := g.Dig(0, 0); !errors.Is(err, CellOpened) {
		t.Fatal(err)
	}
	if g.Moves != 1 {
		t.Fatal("invalid move counted")
	}
}

func TestView(t *testing.T) {
	g := testGame()
	if err := g.Dig(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := g.Dig(2, 0); err != nil {
		t.Fatal(err)
	}
	v := g.View()
	if v.Cells[0] != "ore" || v.Cells[1] != "hidden" || v.Cells[2] != "empty" || v.ID != g.ID || v.Player != g.Player || v.Moves != 2 || v.Ore != 1 || v.Status != StatusPlaying {
		t.Fatalf("bad view: %+v", v)
	}
}
