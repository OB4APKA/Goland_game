package statsService

import (
	"context"
	"errors"
	"strings"
	"testing"
	"underground/internal/models"
)

type testStorage struct {
	stats           *models.PlayerStats
	events          []models.GameFinish
	getErr, saveErr error
	gets            int
}

func (s *testStorage) Get(ctx context.Context, player string) (*models.PlayerStats, error) {
	s.gets++
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.stats != nil {
		return s.stats, nil
	}
	return &models.PlayerStats{Player: player}, nil
}

func (s *testStorage) Save(ctx context.Context, event models.GameFinish) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.events = append(s.events, event)
	return nil
}

type testCache struct {
	stats                     *models.PlayerStats
	getErr, setErr, deleteErr error
	sets, deletes             int
}

func (c *testCache) Get(ctx context.Context, player string) (*models.PlayerStats, bool, error) {
	if c.getErr != nil {
		return nil, false, c.getErr
	}
	return c.stats, c.stats != nil, nil
}

func (c *testCache) Set(ctx context.Context, stats *models.PlayerStats) error {
	c.sets++
	if c.setErr != nil {
		return c.setErr
	}
	c.stats = stats
	return nil
}

func (c *testCache) Delete(ctx context.Context, player string) error {
	c.deletes++
	if c.deleteErr != nil {
		return c.deleteErr
	}
	c.stats = nil
	return nil
}

func TestGetStats(t *testing.T) {
	ctx := context.Background()
	want := &models.PlayerStats{Player: "ilya", Games: 3, Won: 2, Lost: 1, Ore: 5}
	st := &testStorage{stats: want}
	cache := &testCache{}
	s := NewStatsService(st, cache)
	got, err := s.GetPlayerStats(ctx, " ilya ")
	if err != nil || *got != *want || st.gets != 1 || cache.sets != 1 {
		t.Fatal("cache miss", err)
	}
	got, err = s.GetPlayerStats(ctx, "ilya")
	if err != nil || *got != *want || st.gets != 1 || cache.sets != 1 {
		t.Fatal("cache hit", err)
	}
}

func TestEmptyStats(t *testing.T) {
	s := NewStatsService(&testStorage{}, &testCache{})
	got, err := s.GetPlayerStats(context.Background(), "new")
	if err != nil || *got != (models.PlayerStats{Player: "new"}) {
		t.Fatal("bad empty stats", err)
	}
}

func TestGetErrors(t *testing.T) {
	ctx := context.Background()
	errDB := errors.New("db unavailable")
	errCache := errors.New("cache unavailable")
	st := &testStorage{getErr: errDB}
	cache := &testCache{getErr: errCache, setErr: errCache}
	s := NewStatsService(st, cache)
	if _, err := s.GetPlayerStats(ctx, "ilya"); !errors.Is(err, errDB) {
		t.Fatal(err)
	}
	st.getErr = nil
	if got, err := s.GetPlayerStats(ctx, "ilya"); err != nil || got.Player != "ilya" || cache.sets != 1 {
		t.Fatal("fallback failed", err)
	}
	for _, name := range []string{" ", strings.Repeat("a", 51)} {
		if _, err := s.GetPlayerStats(ctx, name); !errors.Is(err, InvalidPlayer) {
			t.Fatal(err)
		}
	}
}

func TestHandle(t *testing.T) {
	ctx := context.Background()
	st := &testStorage{}
	cache := &testCache{stats: &models.PlayerStats{Player: "ilya"}}
	s := NewStatsService(st, cache)
	event := models.GameFinish{GameID: "game-1", Player: "ilya", Won: true, Ore: 2, Moves: 3}
	if err := s.Handle(ctx, event); err != nil {
		t.Fatal(err)
	}
	if len(st.events) != 1 || st.events[0] != event || cache.stats != nil || cache.deletes != 1 {
		t.Fatal("bad handle")
	}
}

func TestHandleErrors(t *testing.T) {
	ctx := context.Background()
	errDB := errors.New("db unavailable")
	errCache := errors.New("cache unavailable")
	st := &testStorage{saveErr: errDB}
	cache := &testCache{deleteErr: errCache}
	s := NewStatsService(st, cache)
	event := models.GameFinish{GameID: "game-1", Player: "ilya"}
	if err := s.Handle(ctx, event); !errors.Is(err, errDB) || cache.deletes != 0 {
		t.Fatal("db error", err)
	}
	st.saveErr = nil
	if err := s.Handle(ctx, event); !errors.Is(err, errCache) || len(st.events) != 1 {
		t.Fatal("cache error", err)
	}
}
