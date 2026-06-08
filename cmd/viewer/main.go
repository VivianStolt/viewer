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

	mux.HandleFunc("/", handlers.Handler)

	log.Fatal(http.ListenAndServe(":"+config.Port, mux))
}
