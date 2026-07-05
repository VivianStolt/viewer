package handlers

import (
	"html/template"
	"log"
	"net/http"
	"slices"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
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
	allCars := markFavorited(db.CarList, GetFavorites(r))
	filters := filtersFromQuery(r.URL.Query())
	filteredCars := utils.Apply(allCars, filters...)

	var recommendations *models.RecommendData
	if !hasActiveFilters(r.URL.Query()) { // Only giving recommendations if nothing is being searched.
		if rec := getRecommendations(r, db); rec.Cars != nil {
			recommendations = &rec
		}
	}

	cars, pagination, paginationErr := buildCatalogPageData(r, filteredCars)
	page := models.PageData{
		Cars:            cars,
		Manufacturers:   db.ManuList,
		Categories:      db.CateList,
		Filters:         filterFormFromRequest(r),
		PageInfo:        pagination,
		ErrorMessage:    paginationErr,
		Recommendations: recommendations,
	}
	db.mu.RUnlock()

	if paginationErr != "" {
		log.Println(paginationErr)
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
		return
	}

	templateName := "index.html"
	if r.Header.Get("HX-Request") == "true" {
		templateName = "load-more-results"
	}

	if err := templates["index.html"].ExecuteTemplate(w, templateName, page); err != nil {
		log.Println(err)
		http.Error(w, config.Error500Message, http.StatusInternalServerError)
	}
}

func contains(slice []string, item string) bool {
	return slices.Contains(slice, item)
}

func (db *Database) DetailHandler(w http.ResponseWriter, r *http.Request) {
	ids := getIDs(r)
	if len(ids) != 1 {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	cars := idToCar(db, ids)
	if len(cars) == 0 {
		http.Error(w, "car not found", http.StatusNotFound)
		return
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := templates["index.html"].ExecuteTemplate(w, "details-card", cars[0]); err != nil {
			log.Println(err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	db.mu.RLock()
	page := models.PageData{
		Cars:          markFavorited(db.CarList, GetFavorites(r)),
		Manufacturers: db.ManuList,
		Categories:    db.CateList,
		SelectedCar:   cars[0],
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

		funcMap := template.FuncMap{
			"contains": contains,
		}

		tmpl := template.New(page).Funcs(funcMap)

		tmpl, err := tmpl.ParseFiles("../../web/template/" + page)
		if err != nil {
			invalidTemplates = append(invalidTemplates, page)
			continue
		}

		tmpl = template.Must(tmpl.ParseGlob("../../web/template/components/*.html"))
		tmpl = template.Must(tmpl.ParseGlob("../../web/static/img/*.svg"))
		templates[page] = tmpl
	}

	return invalidTemplates
}

func filterFormFromRequest(r *http.Request) models.FilterForm {
	q := r.URL.Query()
	return models.FilterForm{
		Query:         q.Get("search"),
		MinHP:         q.Get("min_hp"),
		MaxHP:         q.Get("max_hp"),
		MinYear:       q.Get("min_year"),
		MaxYear:       q.Get("max_year"),
		Manufacturers: q["manufacturer"],
		Categories:    q["category"],
		Transmission:  q.Get("transmission"),
		Favorites:     q.Get("fav"),
	}

}
func EmptyElementHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(""))
}
