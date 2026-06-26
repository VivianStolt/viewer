package handlers

import (
	"html/template"
	"log"
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

var templates = make(map[string]*template.Template)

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

	if err := templates["index.html"].Execute(w, page); err != nil {
		log.Println(err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func GetTemplates(pages []string) []string {
	invalidTemplates := []string{}

	for _, page := range pages {
		if _, ok := templates[page]; ok {
			invalidTemplates = append(invalidTemplates, page)
			continue
		}

		tmpl, err := template.ParseFiles("../../web/template/" + page)
		if err != nil {
			invalidTemplates = append(invalidTemplates, page)
			continue
		}

		template.Must(tmpl.ParseGlob("../../web/template/components/*.html"))
		template.Must(tmpl.ParseGlob("../../web/static/img/*.svg"))
		templates[page] = tmpl
	}

	return invalidTemplates
}

func EmptyElementHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(""))
}
