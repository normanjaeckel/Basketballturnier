package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/normanjaeckel/Basketballturnier/internal/model"
	"github.com/normanjaeckel/Basketballturnier/internal/sse"
	"github.com/normanjaeckel/Basketballturnier/internal/tournament"
)

type Server struct {
	store  *model.Store
	broker *sse.Broker
}

func NewServer(store *model.Store, broker *sse.Broker) *Server {
	return &Server{
		store:  store,
		broker: broker,
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /events", s.handleEvents)
	mux.HandleFunc("POST /tournament/start", s.handleStartTournament)
	mux.HandleFunc("GET /games/{id}/edit", s.handleEditGameForm)
	mux.HandleFunc("GET /close-modal", s.handleCloseModal)
	mux.HandleFunc("POST /games/{id}/score", s.handleSaveScore)
}

func formatDatastarPatch(selector, fragments string) string {
	var sb strings.Builder
	sb.WriteString("event: datastar-patch\n")
	sb.WriteString("data: selector " + selector + "\n")
	sb.WriteString("data: merge morph\n")
	
	for _, line := range strings.Split(fragments, "\n") {
		sb.WriteString("data: fragments " + line + "\n")
	}
	sb.WriteString("\n")
	return sb.String()
}

func (s *Server) broadcastUpdate() {
	var htmlStr strings.Builder
	s.store.WithRead(func(t *model.Tournament) {
		var component templ.Component
		if !t.Started {
			component = SetupView("")
		} else {
			component = DashboardView(t)
		}
		_ = component.Render(nil, &htmlStr)
	})

	msg := formatDatastarPatch("#main-content", htmlStr.String())
	s.broker.Broadcast(msg)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.store.WithRead(func(t *model.Tournament) {
		var comp templ.Component
		if !t.Started {
			comp = Layout("Basketballturnier - Setup", false, SetupView(""))
		} else {
			comp = Layout("Basketballturnier - Dashboard", true, DashboardView(t))
		}
		_ = comp.Render(r.Context(), w)
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	ch := s.broker.Subscribe()
	defer s.broker.Unsubscribe(ch)

	s.store.WithRead(func(t *model.Tournament) {
		var sb strings.Builder
		var comp templ.Component
		if !t.Started {
			comp = SetupView("")
		} else {
			comp = DashboardView(t)
		}
		_ = comp.Render(r.Context(), &sb)

		msg := formatDatastarPatch("#main-content", sb.String())
		_, _ = w.Write([]byte(msg))
		flusher.Flush()
	})

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			_, _ = w.Write([]byte(msg))
			flusher.Flush()
		}
	}
}

func (s *Server) handleStartTournament(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	input := r.FormValue("players_input")
	var rawNames []string
	lines := strings.Split(input, "\n")
	for _, l := range lines {
		parts := strings.Split(l, ",")
		for _, p := range parts {
			cleaned := strings.TrimSpace(p)
			if cleaned != "" {
				rawNames = append(rawNames, cleaned)
			}
		}
	}

	if len(rawNames) < model.MinPlayers {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		var sb strings.Builder
		comp := SetupView(fmt.Sprintf("Mindestens %d Spieler erforderlich (aktuell: %d).", model.MinPlayers, len(rawNames)))
		_ = comp.Render(r.Context(), &sb)
		_, _ = w.Write([]byte(sb.String()))
		return
	}

	err := s.store.WithWrite(func(t *model.Tournament) error {
		players := make([]string, len(rawNames))
		copy(players, rawNames)
		for i := len(players) - 1; i > 0; i-- {
			j := pseudoRand(i + 1)
			players[i], players[j] = players[j], players[i]
		}

		t.Players = players
		t.Started = true
		t.GameResults = make(map[string]model.GameResult)
		return nil
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broadcastUpdate()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func pseudoRand(n int) int {
	return int(time.Now().UnixNano() % int64(n))
}

func (s *Server) handleEditGameForm(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	var comp templ.Component

	s.store.WithRead(func(t *model.Tournament) {
		virtualGames := tournament.GetVirtualGames(t)
		var targetGame *tournament.VirtualGame
		for i := range virtualGames {
			if virtualGames[i].ID == gameID {
				targetGame = &virtualGames[i]
				break
			}
		}
		if targetGame == nil {
			return
		}

		var pAName, pBName string
		if targetGame.PlayerAIndex != nil && *targetGame.PlayerAIndex < len(t.Players) {
			pAName = t.Players[*targetGame.PlayerAIndex]
		}
		if targetGame.PlayerBIndex != nil && *targetGame.PlayerBIndex < len(t.Players) {
			pBName = t.Players[*targetGame.PlayerBIndex]
		}

		if targetGame.Phase != "preliminary" {
			resolved := tournament.GetResolvedKoGames(t)
			for _, ko := range resolved {
				if ko.ID == targetGame.ID {
					pAName = ko.PlayerAName
					pBName = ko.PlayerBName
				}
			}
		}

		comp = EditGameModal(targetGame.ID, pAName, pBName, targetGame.ScoreA, targetGame.ScoreB)
	})

	if comp != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = comp.Render(r.Context(), w)
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}

func (s *Server) handleCloseModal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte("<div id=\"edit-modal\"></div>"))
}

func (s *Server) handleSaveScore(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	scoreAStr := r.FormValue("score_a")
	scoreBStr := r.FormValue("score_b")

	scoreA, err1 := strconv.Atoi(scoreAStr)
	scoreB, err2 := strconv.Atoi(scoreBStr)

	if err1 != nil || err2 != nil || scoreA < 0 || scoreB < 0 {
		http.Error(w, "Invalid score values", http.StatusBadRequest)
		return
	}

	err := s.store.WithWrite(func(t *model.Tournament) error {
		now := time.Now()
		if t.GameResults == nil {
			t.GameResults = make(map[string]model.GameResult)
		}
		t.GameResults[gameID] = model.GameResult{
			ScoreA:    scoreA,
			ScoreB:    scoreB,
			EnteredAt: now,
		}
		return nil
	})

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.broadcastUpdate()
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
