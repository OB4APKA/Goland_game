package gameService

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	mathrand "math/rand"
	"strings"
	"unicode/utf8"
)

const (
	Size          = 3
	MaxMoves      = 5
	Goal          = 2
	StatusPlaying = "playing"
	StatusWon     = "won"
	StatusLost    = "lost"
)

var (
	InvalidPlayer = errors.New("invalid player name")
	InvalidCell   = errors.New("invalid cell")
	CellOpened    = errors.New("cell already opened")
	GameOver      = errors.New("game is over")
	GameNotFound  = errors.New("game not found")
)

type Cell struct {
	Ore  bool
	Open bool
}

type Game struct {
	ID        string
	Player    string
	Cells     []Cell
	Moves     int
	Ore       int
	Status    string
	Published bool
}

func NewGame(player string) (*Game, error) {
	player = strings.TrimSpace(player)
	if player == "" || utf8.RuneCountInString(player) > 50 {
		return nil, InvalidPlayer
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, err
	}
	game := &Game{ID: hex.EncodeToString(id[:]), Player: player, Cells: make([]Cell, Size*Size), Status: StatusPlaying}
	for _, i := range mathrand.Perm(Size * Size)[:3] {
		game.Cells[i].Ore = true
	}
	return game, nil
}

func (g *Game) Dig(x, y int) error {
	if g.Status != StatusPlaying {
		return GameOver
	}
	if x < 0 || x >= Size || y < 0 || y >= Size {
		return InvalidCell
	}
	cell := &g.Cells[y*Size+x]
	if cell.Open {
		return CellOpened
	}
	cell.Open = true
	g.Moves++
	if cell.Ore {
		g.Ore++
	}
	if g.Ore >= Goal {
		g.Status = StatusWon
	} else if g.Moves >= MaxMoves {
		g.Status = StatusLost
	}
	return nil
}
