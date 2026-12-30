package tournament

import (
	"fmt"
	"sort"
	"time"

	"github.com/normanjaeckel/Basketballturnier/internal/model"
)

type Standing struct {
	PlayerIndex    int     `json:"player_index"`
	PlayerName     string  `json:"player_name"`
	Points         int     `json:"points"`
	BasketsFor     int     `json:"baskets_for"`
	BasketsAgainst int     `json:"baskets_against"`
	BasketDiff     int     `json:"basket_diff"`
	GamesPlayed    int     `json:"games_played"`
	Byes           int     `json:"byes"`
	AvgBaskets     float64 `json:"avg_baskets"`
	Rank           int     `json:"rank"`
}

type VirtualGame struct {
	ID           string
	Phase        string
	Round        int
	Index        int
	PlayerAIndex *int
	PlayerBIndex *int
	IsBye        bool
	ScoreA       *int
	ScoreB       *int
	EnteredAt    *time.Time
}

func GeneratePreliminaryGames(players []string, preliminaryRounds int) []VirtualGame {
	n := len(players)
	var games []VirtualGame

	if n < model.MinPlayers || preliminaryRounds <= 0 {
		return games
	}

	if n%2 != 0 {
		for r := 0; r < preliminaryRounds; r++ {
			byeIdx := (n - 1 - r) % n
			if byeIdx < 0 {
				byeIdx += n
			}

			idBye := fmt.Sprintf("vr-%d-bye-%d", r+1, byeIdx)
			games = append(games, VirtualGame{
				ID:           idBye,
				Phase:        "preliminary",
				Round:        r + 1,
				Index:        -1 - byeIdx,
				PlayerAIndex: &byeIdx,
				IsBye:        true,
			})

			var remaining []int
			for i := 0; i < n; i++ {
				if i != byeIdx {
					remaining = append(remaining, i)
				}
			}

			half := len(remaining) / 2
			for i := 0; i < half; i++ {
				pA := remaining[i]
				pB := remaining[len(remaining)-1-i]

				if r%2 != 0 {
					pA, pB = pB, pA
				}

				id := fmt.Sprintf("vr-%d-%d", r+1, i)
				games = append(games, VirtualGame{
					ID:           id,
					Phase:        "preliminary",
					Round:        r + 1,
					Index:        i,
					PlayerAIndex: &pA,
					PlayerBIndex: &pB,
					IsBye:        false,
				})
			}
		}
	} else {
		movable := make([]int, n-1)
		for i := 0; i < n-1; i++ {
			movable[i] = i + 1
		}

		for r := 0; r < preliminaryRounds; r++ {
			currentMovable := make([]int, len(movable))
			copy(currentMovable, movable)
			for step := 0; step < r; step++ {
				last := currentMovable[len(currentMovable)-1]
				copy(currentMovable[1:], currentMovable[:len(currentMovable)-1])
				currentMovable[0] = last
			}

			p0 := 0
			p1 := currentMovable[0]
			if r%2 != 0 {
				p0, p1 = p1, p0
			}

			id0 := fmt.Sprintf("vr-%d-0", r+1)
			games = append(games, VirtualGame{
				ID:           id0,
				Phase:        "preliminary",
				Round:        r + 1,
				Index:        0,
				PlayerAIndex: &p0,
				PlayerBIndex: &p1,
				IsBye:        false,
			})

			rem := currentMovable[1:]
			half := len(rem) / 2
			for i := 0; i < half; i++ {
				pA := rem[i]
				pB := rem[len(rem)-1-i]
				if r%2 != 0 {
					pA, pB = pB, pA
				}

				idi := fmt.Sprintf("vr-%d-%d", r+1, i+1)
				games = append(games, VirtualGame{
					ID:           idi,
					Phase:        "preliminary",
					Round:        r + 1,
					Index:        i + 1,
					PlayerAIndex: &pA,
					PlayerBIndex: &pB,
					IsBye:        false,
				})
			}
		}
	}

	return games
}

func GetVirtualGames(t *model.Tournament) []VirtualGame {
	if t == nil {
		return nil
	}
	n := len(t.Players)
	if n < model.MinPlayers || !t.Started {
		return nil
	}

	rounds := t.PreliminaryRounds
	if rounds <= 0 {
		rounds = 5
	}

	prelim := GeneratePreliminaryGames(t.Players, rounds)
	ko := generateKoGameSkeletons(n)

	resolvedKo := GetResolvedKoGames(t)
	koIndexMap := make(map[string]struct{ a, b *int })
	for _, rko := range resolvedKo {
		koIndexMap[rko.ID] = struct{ a, b *int }{rko.PlayerAIndex, rko.PlayerBIndex}
	}

	for i := range ko {
		if idxs, ok := koIndexMap[ko[i].ID]; ok {
			ko[i].PlayerAIndex = idxs.a
			ko[i].PlayerBIndex = idxs.b
		}
	}

	all := append(prelim, ko...)

	for i := range all {
		if t.GameResults != nil {
			if gr, ok := t.GameResults[all[i].ID]; ok {
				sa := gr.ScoreA
				sb := gr.ScoreB
				ea := gr.EnteredAt
				all[i].ScoreA = &sa
				all[i].ScoreB = &sb
				all[i].EnteredAt = &ea
			}
		}
	}

	return all
}

func generateKoGameSkeletons(n int) []VirtualGame {
	var games []VirtualGame
	if n >= model.QuarterfinalMinPlayers {
		games = append(games,
			VirtualGame{ID: "kf-vf-1", Phase: "quarterfinal", Round: 7, Index: 1},
			VirtualGame{ID: "kf-vf-2", Phase: "quarterfinal", Round: 7, Index: 2},
			VirtualGame{ID: "kf-vf-3", Phase: "quarterfinal", Round: 7, Index: 3},
			VirtualGame{ID: "kf-vf-4", Phase: "quarterfinal", Round: 7, Index: 4},
			VirtualGame{ID: "kf-hf-1", Phase: "semifinal", Round: 8, Index: 1},
			VirtualGame{ID: "kf-hf-2", Phase: "semifinal", Round: 8, Index: 2},
			VirtualGame{ID: "kf-p3", Phase: "third_place", Round: 9, Index: 1},
			VirtualGame{ID: "kf-finale", Phase: "final", Round: 9, Index: 1},
		)
	} else {
		games = append(games,
			VirtualGame{ID: "kf-hf-1", Phase: "semifinal", Round: 8, Index: 1},
			VirtualGame{ID: "kf-hf-2", Phase: "semifinal", Round: 8, Index: 2},
			VirtualGame{ID: "kf-p3", Phase: "third_place", Round: 9, Index: 1},
			VirtualGame{ID: "kf-finale", Phase: "final", Round: 9, Index: 1},
		)
	}
	return games
}

func CalculateStandings(t *model.Tournament) []Standing {
	if t == nil {
		return nil
	}
	n := len(t.Players)
	if n == 0 || !t.Started {
		return nil
	}

	rounds := t.PreliminaryRounds
	if rounds <= 0 {
		rounds = 5
	}
	winPts := t.WinPoints
	if winPts <= 0 {
		winPts = 3
	}

	stats := make(map[int]*struct {
		points         int
		basketsFor     int
		basketsAgainst int
		gamesPlayed    int
		byes           int
	})

	for i := 0; i < n; i++ {
		stats[i] = &struct {
			points         int
			basketsFor     int
			basketsAgainst int
			gamesPlayed    int
			byes           int
		}{}
	}

	prelimGames := GeneratePreliminaryGames(t.Players, rounds)

	directGames := make(map[int]map[int]struct{ sa, sb int })

	for _, g := range prelimGames {
		if g.IsBye {
			continue
		}
		if t.GameResults == nil {
			continue
		}
		gr, ok := t.GameResults[g.ID]
		if !ok {
			continue
		}
		if g.PlayerAIndex == nil || g.PlayerBIndex == nil {
			continue
		}

		a := *g.PlayerAIndex
		b := *g.PlayerBIndex
		sa := gr.ScoreA
		sb := gr.ScoreB

		if directGames[a] == nil {
			directGames[a] = make(map[int]struct{ sa, sb int })
		}
		if directGames[b] == nil {
			directGames[b] = make(map[int]struct{ sa, sb int })
		}
		directGames[a][b] = struct{ sa, sb int }{sa, sb}
		directGames[b][a] = struct{ sa, sb int }{sb, sa}

		if stA, ok := stats[a]; ok {
			stA.gamesPlayed++
			stA.basketsFor += sa
			stA.basketsAgainst += sb
			if sa > sb {
				stA.points += winPts
			} else if sa == sb {
				stA.points += 1
			}
		}

		if stB, ok := stats[b]; ok {
			stB.gamesPlayed++
			stB.basketsFor += sb
			stB.basketsAgainst += sa
			if sb > sa {
				stB.points += winPts
			} else if sa == sb {
				stB.points += 1
			}
		}
	}

	avgBaskets := make(map[int]float64)
	for i := 0; i < n; i++ {
		st := stats[i]
		if st.gamesPlayed > 0 {
			avgBaskets[i] = float64(st.basketsFor) / float64(st.gamesPlayed)
		} else {
			avgBaskets[i] = 0.0
		}
	}

	for _, g := range prelimGames {
		if !g.IsBye {
			continue
		}
		if g.PlayerAIndex == nil {
			continue
		}
		a := *g.PlayerAIndex
		if st, ok := stats[a]; ok {
			avg := avgBaskets[a]
			roundedAvg := int(roundHalfUp(avg))

			st.byes++
			st.points += 1
			st.basketsFor += roundedAvg
			st.basketsAgainst += roundedAvg
		}
	}

	var standings []Standing
	for i := 0; i < n; i++ {
		st := stats[i]
		diff := st.basketsFor - st.basketsAgainst
		standings = append(standings, Standing{
			PlayerIndex:    i,
			PlayerName:     t.Players[i],
			Points:         st.points,
			BasketsFor:     st.basketsFor,
			BasketsAgainst: st.basketsAgainst,
			BasketDiff:     diff,
			GamesPlayed:    st.gamesPlayed,
			Byes:           st.byes,
			AvgBaskets:     avgBaskets[i],
		})
	}

	sort.Slice(standings, func(i, j int) bool {
		si, sj := standings[i], standings[j]
		if si.Points != sj.Points {
			return si.Points > sj.Points
		}
		if si.BasketDiff != sj.BasketDiff {
			return si.BasketDiff > sj.BasketDiff
		}
		if si.BasketsFor != sj.BasketsFor {
			return si.BasketsFor > sj.BasketsFor
		}

		if directGames[si.PlayerIndex] != nil {
			if match, ok := directGames[si.PlayerIndex][sj.PlayerIndex]; ok {
				if match.sa > match.sb {
					return true
				} else if match.sa < match.sb {
					return false
				}
			}
		}

		return si.PlayerIndex < sj.PlayerIndex
	})

	for i := range standings {
		standings[i].Rank = i + 1
	}

	return standings
}

func roundHalfUp(val float64) float64 {
	return float64(int(val + 0.5))
}

func IsPreliminaryFinished(t *model.Tournament) bool {
	if t == nil {
		return false
	}
	rounds := t.PreliminaryRounds
	if rounds <= 0 {
		rounds = 5
	}
	prelimGames := GeneratePreliminaryGames(t.Players, rounds)
	if len(prelimGames) == 0 {
		return false
	}

	for _, g := range prelimGames {
		if g.IsBye {
			continue
		}
		if t.GameResults == nil {
			return false
		}
		if _, ok := t.GameResults[g.ID]; !ok {
			return false
		}
	}
	return true
}

type ResolvedKoGame struct {
	ID           string
	Phase        string
	Round        int
	Index        int
	PlayerAName  string
	PlayerBName  string
	PlayerAIndex *int
	PlayerBIndex *int
	ScoreA       *int
	ScoreB       *int
	WinnerName   string
	IsDetermined bool
}

func GetResolvedKoGames(t *model.Tournament) []ResolvedKoGame {
	if t == nil {
		return nil
	}
	n := len(t.Players)
	if n < model.MinPlayers || !t.Started {
		return nil
	}

	standings := CalculateStandings(t)
	rankToIdx := make(map[int]int)
	for _, st := range standings {
		rankToIdx[st.Rank] = st.PlayerIndex
	}

	getIdxByRank := func(r int) *int {
		if idx, ok := rankToIdx[r]; ok {
			return &idx
		}
		return nil
	}

	getName := func(idx *int) string {
		if idx == nil {
			return "?"
		}
		if *idx >= 0 && *idx < len(t.Players) {
			return t.Players[*idx]
		}
		return "?"
	}

	getStoredScore := func(id string) (*int, *int) {
		if t.GameResults != nil {
			if gr, ok := t.GameResults[id]; ok {
				sa := gr.ScoreA
				sb := gr.ScoreB
				return &sa, &sb
			}
		}
		return nil, nil
	}

	getWinner := func(id string, idxA, idxB *int) *int {
		sa, sb := getStoredScore(id)
		if sa == nil || sb == nil || idxA == nil || idxB == nil {
			return nil
		}
		if *sa > *sb {
			return idxA
		}
		if *sb > *sa {
			return idxB
		}
		rankA, rankB := 999, 999
		for _, st := range standings {
			if st.PlayerIndex == *idxA {
				rankA = st.Rank
			}
			if st.PlayerIndex == *idxB {
				rankB = st.Rank
			}
		}
		if rankA < rankB {
			return idxA
		}
		return idxB
	}

	var result []ResolvedKoGame

	if n >= model.QuarterfinalMinPlayers {
		vf1A, vf1B := getIdxByRank(1), getIdxByRank(8)
		vf2A, vf2B := getIdxByRank(4), getIdxByRank(5)
		vf3A, vf3B := getIdxByRank(2), getIdxByRank(7)
		vf4A, vf4B := getIdxByRank(3), getIdxByRank(6)

		wVf1 := getWinner("kf-vf-1", vf1A, vf1B)
		wVf2 := getWinner("kf-vf-2", vf2A, vf2B)
		wVf3 := getWinner("kf-vf-3", vf3A, vf3B)
		wVf4 := getWinner("kf-vf-4", vf4A, vf4B)

		addGameResult := func(id string, phase string, a, b *int) {
			sa, sb := getStoredScore(id)
			w := getWinner(id, a, b)
			result = append(result, ResolvedKoGame{
				ID:           id,
				Phase:        phase,
				PlayerAName:  getName(a),
				PlayerBName:  getName(b),
				PlayerAIndex: a,
				PlayerBIndex: b,
				ScoreA:       sa,
				ScoreB:       sb,
				WinnerName:   getName(w),
				IsDetermined: a != nil && b != nil,
			})
		}

		addGameResult("kf-vf-1", "quarterfinal", vf1A, vf1B)
		addGameResult("kf-vf-2", "quarterfinal", vf2A, vf2B)
		addGameResult("kf-vf-3", "quarterfinal", vf3A, vf3B)
		addGameResult("kf-vf-4", "quarterfinal", vf4A, vf4B)

		hf1A, hf1B := wVf1, wVf2
		hf2A, hf2B := wVf3, wVf4

		wHf1 := getWinner("kf-hf-1", hf1A, hf1B)
		wHf2 := getWinner("kf-hf-2", hf2A, hf2B)

		addGameResult("kf-hf-1", "semifinal", hf1A, hf1B)
		addGameResult("kf-hf-2", "semifinal", hf2A, hf2B)

		getLoser := func(id string, a, b *int) *int {
			w := getWinner(id, a, b)
			if w == nil || a == nil || b == nil {
				return nil
			}
			if *w == *a {
				return b
			}
			return a
		}

		lHf1 := getLoser("kf-hf-1", hf1A, hf1B)
		lHf2 := getLoser("kf-hf-2", hf2A, hf2B)

		addGameResult("kf-p3", "third_place", lHf1, lHf2)
		addGameResult("kf-finale", "final", wHf1, wHf2)

	} else {
		hf1A, hf1B := getIdxByRank(1), getIdxByRank(4)
		hf2A, hf2B := getIdxByRank(2), getIdxByRank(3)

		wHf1 := getWinner("kf-hf-1", hf1A, hf1B)
		wHf2 := getWinner("kf-hf-2", hf2A, hf2B)

		addGameResult := func(id string, phase string, a, b *int) {
			sa, sb := getStoredScore(id)
			w := getWinner(id, a, b)
			result = append(result, ResolvedKoGame{
				ID:           id,
				Phase:        phase,
				PlayerAName:  getName(a),
				PlayerBName:  getName(b),
				PlayerAIndex: a,
				PlayerBIndex: b,
				ScoreA:       sa,
				ScoreB:       sb,
				WinnerName:   getName(w),
				IsDetermined: a != nil && b != nil,
			})
		}

		addGameResult("kf-hf-1", "semifinal", hf1A, hf1B)
		addGameResult("kf-hf-2", "semifinal", hf2A, hf2B)

		getLoser := func(id string, a, b *int) *int {
			w := getWinner(id, a, b)
			if w == nil || a == nil || b == nil {
				return nil
			}
			if *w == *a {
				return b
			}
			return a
		}

		lHf1 := getLoser("kf-hf-1", hf1A, hf1B)
		lHf2 := getLoser("kf-hf-2", hf2A, hf2B)

		addGameResult("kf-p3", "third_place", lHf1, lHf2)
		addGameResult("kf-finale", "final", wHf1, wHf2)
	}

	return result
}
