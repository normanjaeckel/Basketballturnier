package tournament

import (
	"testing"

	"github.com/normanjaeckel/Basketballturnier/internal/model"
)

func TestGeneratePreliminaryGamesOdd(t *testing.T) {
	players := []string{"Alice", "Bob", "Charlie", "David", "Eve"} // 5 players
	games := GeneratePreliminaryGames(players, 6)

	if len(games) == 0 {
		t.Fatalf("expected preliminary games to be generated")
	}

	r1Games := 0
	for _, g := range games {
		if g.Round == 1 {
			r1Games++
			if g.IsBye {
				if *g.PlayerAIndex != 4 {
					t.Errorf("expected player 4 to have bye in round 1, got %d", *g.PlayerAIndex)
				}
			}
		}
	}
	if r1Games != 3 {
		t.Errorf("expected 3 entries for round 1, got %d", r1Games)
	}
}

func TestGeneratePreliminaryGamesEven(t *testing.T) {
	players := []string{"P1", "P2", "P3", "P4", "P5", "P6"} // 6 players
	games := GeneratePreliminaryGames(players, 6)

	for _, g := range games {
		if g.IsBye {
			t.Errorf("even player count should not have bye games")
		}
	}
}

func TestCalculateStandingsAndByes(t *testing.T) {
	players := []string{"P0", "P1", "P2", "P3", "P4"}
	scA, scB := 10, 5
	prelim := GeneratePreliminaryGames(players, 6)
	var targetGameID string
	var pA int
	for _, g := range prelim {
		if g.Round == 1 && !g.IsBye {
			targetGameID = g.ID
			pA = *g.PlayerAIndex
			break
		}
	}

	gameResults := map[string]model.GameResult{
		targetGameID: {
			ScoreA: scA,
			ScoreB: scB,
		},
	}

	tourn := &model.Tournament{
		Players:     players,
		GameResults: gameResults,
		Started:     true,
	}

	standings := CalculateStandings(tourn)
	if len(standings) != 5 {
		t.Fatalf("expected 5 standings, got %d", len(standings))
	}

	var pSt Standing
	for _, st := range standings {
		if st.PlayerIndex == pA {
			pSt = st
		}
	}

	if pSt.Points < 3 {
		t.Errorf("expected player %d to have at least 3 points, got %d", pA, pSt.Points)
	}
	if pSt.BasketsFor != 20 {
		t.Errorf("expected player %d to have 20 baskets for, got %d", pA, pSt.BasketsFor)
	}
}
