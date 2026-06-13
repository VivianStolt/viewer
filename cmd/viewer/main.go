package main

import (
	"log"
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/handlers"
)

func main() {
	mux := http.NewServeMux()
	utils.ParsePort(&config.Port)
	utils.DisplayWelcomeMessage()

	db := handlers.Database{}
	if err := db.UpdateDB(); err != nil {
		log.Println(config.UnableToFetchError)
	}

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("../../web/static"))))
	mux.HandleFunc("/", db.Handler)

	log.Fatal(http.ListenAndServe(":"+config.Port, mux))
}
