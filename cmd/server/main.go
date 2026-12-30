package main

import (
	"flag"
	"log"
	"net/http"
	"path/filepath"

	"github.com/normanjaeckel/Basketballturnier/internal/model"
	"github.com/normanjaeckel/Basketballturnier/internal/sse"
	"github.com/normanjaeckel/Basketballturnier/internal/web"
)

func main() {
	port := flag.String("port", "8080", "HTTP server port")
	dataDir := flag.String("data", ".", "Directory for tournament.json persistence")
	flag.Parse()

	dbPath := filepath.Join(*dataDir, "tournament.json")

	store, err := model.NewStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize tournament store: %v", err)
	}

	broker := sse.NewBroker()
	serverweb := web.NewServer(store, broker)

	mux := http.NewServeMux()
	serverweb.RegisterRoutes(mux)

	addr := ":" + *port
	log.Printf("Starting Basketballturnier server on http://localhost%s (Persistenz: %s)", addr, dbPath)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
