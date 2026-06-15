package handlers

import (
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func (db *Database) Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
		return
	}

	db.mu.RLock() // Making database read-only until PageData is structured.
	page := models.PageData{
		Manufacturers: db.ManuList,
		Categories:    db.CateList,
		Cars:          db.CarList,
	}
	db.mu.RUnlock()

	utils.GetTemplate("index.html").Execute(w, page)
}
