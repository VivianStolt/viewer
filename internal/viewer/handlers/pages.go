package handlers

import (
	"log"
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func (db *Database) Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
		return
	}

	page := models.PageData{
		Manufacturers: db.ManuList,
		Categories:    db.CateList,
		Cars:          utils.Apply(db.CarList, filtersFromQuery(r.URL.Query())...),
		Filters:       filterFormFromRequest(r),
	}

	tmpl := utils.GetTemplate("index.html")
	if r.Header.Get("HX-Request") == "true" {
		if err := tmpl.ExecuteTemplate(w, "filter-results", page); err != nil {
			log.Println(err)
			http.Error(w, "template render failed", http.StatusInternalServerError)
		}
		return
	}

	if err := tmpl.Execute(w, page); err != nil {
		log.Println(err)
		http.Error(w, "template render failed", http.StatusInternalServerError)
	}
}

func filterFormFromRequest(r *http.Request) models.FilterForm {
	q := r.URL.Query()
	return models.FilterForm{
		Query: q.Get("search"),
	}
}
