package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	MinPlayers             = 5
	QuarterfinalMinPlayers = 10
)

// GameResult stores outcome data per game.
type GameResult struct {
	ScoreA    int       `json:"score_a"`
	ScoreB    int       `json:"score_b"`
	EnteredAt time.Time `json:"entered_at"`
}

type Tournament struct {
	Players           []string              `json:"players"`
	PreliminaryRounds int                   `json:"preliminary_rounds"`
	WinPoints         int                   `json:"win_points"` // 3 or 2 points for a win
	GameResults       map[string]GameResult `json:"game_results"`
	Started           bool                  `json:"started"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	t    *Tournament
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path: path,
		t: &Tournament{
			PreliminaryRounds: 5,
			WinPoints:         3,
			GameResults:       make(map[string]GameResult),
			Started:           false,
		},
	}
	if err := s.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}

	t := &Tournament{}
	if err := json.Unmarshal(data, t); err != nil {
		return err
	}
	if t.GameResults == nil {
		t.GameResults = make(map[string]GameResult)
	}
	if t.PreliminaryRounds <= 0 {
		t.PreliminaryRounds = 5
	}
	if t.WinPoints <= 0 {
		t.WinPoints = 3
	}
	s.t = t
	return nil
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	dir := filepath.Dir(s.path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	data, err := json.MarshalIndent(s.t, "", "  ")
	if err != nil {
		return err
	}

	tmpFile := s.path + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		return err
	}

	return os.Rename(tmpFile, s.path)
}

func (s *Store) WithRead(fn func(t *Tournament)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(s.t)
}

func (s *Store) WithWrite(fn func(t *Tournament) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := fn(s.t); err != nil {
		return err
	}
	return s.saveLocked()
}
