package main

import (
	"log"
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/handlers"
)

func main() {
	// Fetching all templates to memory, so don't have to repeat that on each load.
	if invalid := handlers.GetTemplates([]string{"index.html"}); len(invalid) != 0 {
		log.Fatalf("%v%v", config.InvalidTemplateError, invalid)
	}

	utils.ParseFlags()
	utils.DisplayWelcomeMessage()

	mux := http.NewServeMux()
	db := &handlers.Database{}
	go handlers.SyncDB(db) // Start loop to keep API updated. Fetches and updates data every 60s

	mux.HandleFunc("/", db.Handler)
	mux.HandleFunc("GET /compare", db.CompareHandler)
	mux.HandleFunc("GET /cart", db.CartHandler)
	mux.HandleFunc("GET /details", db.DetailHandler)
	mux.HandleFunc("GET /empty", handlers.EmptyElementHandler)
	mux.HandleFunc("POST /favorite", handlers.AddFavorite)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("../../web/static"))))

	log.Fatal(http.ListenAndServe(":"+config.Port, mux))
}
