package tournament

import (
	"testing"

	"github.com/normanjaeckel/Basketballturnier/internal/model"
)

func TestFlowAndKoResolution(t *testing.T) {
	players := []string{"P0", "P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9"}
	tourn := &model.Tournament{
		Players:     players,
		GameResults: make(map[string]model.GameResult),
		Started:     true,
	}

	prelim := GeneratePreliminaryGames(players, 5)
	for _, g := range prelim {
		if !g.IsBye {
			tourn.GameResults[g.ID] = model.GameResult{
				ScoreA: 10,
				ScoreB: 5,
			}
		}
	}

	st := CalculateStandings(tourn)
	if len(st) != 10 {
		t.Fatalf("expected 10 standings, got %d", len(st))
	}

	ko := GetResolvedKoGames(tourn)
	if len(ko) == 0 {
		t.Fatalf("expected resolved ko games")
	}
}

func TestFlowAndKoResolutionSmall(t *testing.T) {
	players := []string{"P0", "P1", "P2", "P3", "P4"}
	tourn := &model.Tournament{
		Players:     players,
		GameResults: make(map[string]model.GameResult),
		Started:     true,
	}

	prelim := GeneratePreliminaryGames(players, 5)
	for _, g := range prelim {
		if !g.IsBye {
			tourn.GameResults[g.ID] = model.GameResult{
				ScoreA: 10,
				ScoreB: 5,
			}
		}
	}

	ko := GetResolvedKoGames(tourn)
	if len(ko) == 0 {
		t.Fatalf("expected resolved ko games")
	}
}
