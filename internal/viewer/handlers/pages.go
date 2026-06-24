package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

var templates = make(map[string]*template.Template)

func (db *Database) Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
		return
	}

	db.mu.RLock() // Making database read-only until PageData is structured.
	filtered := utils.Apply(db.CarList, filtersFromQuery(r.URL.Query())...)
	page := models.PageData{
		Manufacturers: db.ManuList,
		Categories:    db.CateList,
		Filters:       filterFormFromRequest(r),
	}
	db.mu.RUnlock()

	perPage := r.URL.Query().Get("per_page")
	if perPage == "" {
		perPage = "10"
	}

	perPageInt := 10
	if parsed, err := strconv.Atoi(perPage); err == nil && parsed > 0 {
		perPageInt = parsed
	}

	sortOrder := r.URL.Query().Get("sort_order")
	cursor := r.URL.Query().Get("cursor")

	cars, pageInfo, err := PaginateCars(filtered, cursor, sortOrder, perPageInt)
	if err != nil {
		log.Println("pagination error:", err)
		page.ErrorMessage = "Unable to paginate cars"
		page.Cars = filtered
	} else {
		page.Cars = cars
		page.PageInfo = pageInfo
	}
	templateName := "index.html"
	if r.Header.Get("HX-Request") == "true" {
		if cursor != "" {
			templateName = "load-more-results"
		} else {
			templateName = "filter-results"
		}
	}

	if err := templates["index.html"].ExecuteTemplate(w, templateName, page); err != nil {
		log.Println(err)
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
		template.Must(tmpl.ParseGlob("../../web/static/image/*.svg"))
		templates[page] = tmpl
	}

	return invalidTemplates
}

func filterFormFromRequest(r *http.Request) models.FilterForm {
	q := r.URL.Query()
	return models.FilterForm{
		Query: q.Get("search"),
	}
}
