package gameService

import (
	"context"
	"errors"
	"testing"
	"underground/internal/models"
)

var errStorage = errors.New("storage error")
var errKafka = errors.New("kafka error")

type testStorage struct {
	game    *Game
	getErr  error
	saveErr error
	saves   int
	failAt  int
}

func copyGame(g *Game) *Game {
	copy := *g
	copy.Cells = append([]Cell(nil), g.Cells...)
	return &copy
}

func (s *testStorage) Get(ctx context.Context, id string) (*Game, error) {
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.game == nil || s.game.ID != id {
		return nil, GameNotFound
	}
	return copyGame(s.game), nil
}

func (s *testStorage) Save(ctx context.Context, g *Game) error {
	s.saves++
	if s.saveErr != nil && (s.failAt == 0 || s.saves == s.failAt) {
		return s.saveErr
	}
	s.game = copyGame(g)
	return nil
}

type testProducer struct {
	events []models.GameFinish
	err    error
}

func (p *testProducer) Publish(ctx context.Context, event models.GameFinish) error {
	if p.err != nil {
		return p.err
	}
	p.events = append(p.events, event)
	return nil
}

func TestCreateAndGet(t *testing.T) {
	ctx := context.Background()
	st := &testStorage{}
	p := &testProducer{}
	s := NewGameService(st, p)
	view, err := s.CreateGame(ctx, "ilya")
	if err != nil || view.Player != "ilya" || st.game.ID != view.ID {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetGame(ctx, view.ID)
	if err != nil || got.ID != view.ID {
		t.Fatalf("get: %v", err)
	}
	if _, err := s.GetGame(ctx, "missing"); !errors.Is(err, GameNotFound) {
		t.Fatal(err)
	}
	if _, err := s.CreateGame(ctx, ""); !errors.Is(err, InvalidPlayer) {
		t.Fatal(err)
	}
	st.saveErr = errStorage
	if _, err := s.CreateGame(ctx, "ilya"); !errors.Is(err, errStorage) {
		t.Fatal(err)
	}
}

func TestServiceDig(t *testing.T) {
	ctx := context.Background()
	st := &testStorage{game: testGame()}
	p := &testProducer{}
	s := NewGameService(st, p)
	v, err := s.Dig(ctx, "game-1", 0, 0)
	if err != nil || v.Ore != 1 || len(p.events) != 0 {
		t.Fatal("bad move", err)
	}
	if _, err := s.Dig(ctx, "game-1", 0, 0); !errors.Is(err, CellOpened) {
		t.Fatal(err)
	}
	v, err = s.Dig(ctx, "game-1", 1, 0)
	if err != nil || v.Status != StatusWon || !st.game.Published || len(p.events) != 1 {
		t.Fatal("bad win", err)
	}
	want := models.GameFinish{GameID: "game-1", Player: "ilya", Won: true, Ore: 2, Moves: 2}
	if p.events[0] != want {
		t.Fatalf("event = %+v", p.events[0])
	}
	if _, err := s.Dig(ctx, "game-1", 2, 0); !errors.Is(err, GameOver) {
		t.Fatal(err)
	}
	if len(p.events) != 1 {
		t.Fatal("duplicate event")
	}
}

func TestServiceLoss(t *testing.T) {
	ctx := context.Background()
	st := &testStorage{game: testGame()}
	p := &testProducer{}
	s := NewGameService(st, p)
	for _, i := range []int{2, 3, 4, 5, 6} {
		if _, err := s.Dig(ctx, "game-1", i%Size, i/Size); err != nil {
			t.Fatal(err)
		}
	}
	if len(p.events) != 1 || p.events[0].Won || p.events[0].Moves != 5 || p.events[0].Ore != 0 {
		t.Fatal("bad loss event")
	}
}

func TestServiceErrors(t *testing.T) {
	ctx := context.Background()
	st := &testStorage{game: testGame(), getErr: errStorage}
	p := &testProducer{}
	s := NewGameService(st, p)
	if _, err := s.Dig(ctx, "game-1", 0, 0); !errors.Is(err, errStorage) {
		t.Fatal(err)
	}
	st.getErr = nil
	st.saveErr = errStorage
	if _, err := s.Dig(ctx, "game-1", 0, 0); !errors.Is(err, errStorage) {
		t.Fatal(err)
	}
	if st.game.Moves != 0 || len(p.events) != 0 {
		t.Fatal("failed save changed game")
	}
}

func TestPublishRetry(t *testing.T) {
	ctx := context.Background()
	g := testGame()
	if err := g.Dig(0, 0); err != nil {
		t.Fatal(err)
	}
	st := &testStorage{game: g}
	p := &testProducer{err: errKafka}
	s := NewGameService(st, p)
	if _, err := s.Dig(ctx, "game-1", 1, 0); !errors.Is(err, errKafka) {
		t.Fatal(err)
	}
	if st.game.Status != StatusWon || st.game.Published {
		t.Fatal("result not pending")
	}
	if _, err := s.Dig(ctx, "game-1", 1, 0); !errors.Is(err, errKafka) {
		t.Fatal(err)
	}
	p.err = nil
	v, err := s.Dig(ctx, "game-1", 1, 0)
	if err != nil || v.Status != StatusWon || !st.game.Published || len(p.events) != 1 {
		t.Fatal("retry failed", err)
	}
}

func TestPublishSaveError(t *testing.T) {
	ctx := context.Background()
	g := testGame()
	if err := g.Dig(0, 0); err != nil {
		t.Fatal(err)
	}
	st := &testStorage{game: g, saveErr: errStorage, failAt: 2}
	p := &testProducer{}
	s := NewGameService(st, p)
	if _, err := s.Dig(ctx, "game-1", 1, 0); !errors.Is(err, errStorage) {
		t.Fatal(err)
	}
	if st.game.Published || len(p.events) != 1 {
		t.Fatal("bad pending state")
	}
	if _, err := s.Dig(ctx, "game-1", 1, 0); err != nil {
		t.Fatal(err)
	}
	if len(p.events) != 2 || p.events[0] != p.events[1] || !st.game.Published {
		t.Fatal("retry event mismatch")
	}
}
