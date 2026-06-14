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

	// Apply(db.CarList, filtersFromQuery(r.URL.Query())...)

	page := models.PageData{
		Manufacturers: db.ManuList,
		Categories:    db.CateList,
		Cars:          db.CarList,
		Filters:       filterFormFromRequest(r),
	}

	utils.GetTemplate("index.html").Execute(w, page)
}

func filterFormFromRequest(r *http.Request) models.FilterForm {
	q := r.URL.Query()
	return models.FilterForm{
		Query: q.Get("search"),
	}
}
