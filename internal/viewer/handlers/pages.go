package handlers

import (
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	cars := &Cars{}
	page := &models.PageData{}
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		utils.GetTemplate("404.html").Execute(w, nil)
		return
	}
	if err := cars.FetchAllCars("models", &cars.CarList); err != nil {
		page.Error = err.Error()
		w.WriteHeader(http.StatusInternalServerError)
		utils.GetTemplate("index.html").Execute(w, page)
		return
	}
	if err := cars.FetchAllCars("manufacturers", &cars.ManuList); err != nil {
		page.Error = err.Error()
		w.WriteHeader(http.StatusInternalServerError)
		utils.GetTemplate("index.html").Execute(w, page)
		return
	}
	if err := cars.FetchAllCars("categories", &cars.CateList); err != nil {
		page.Error = err.Error()
		w.WriteHeader(http.StatusInternalServerError)
		utils.GetTemplate("index.html").Execute(w, page)
		return
	}

	page.Manufacturers = cars.ManuList
	page.CarCategories = cars.CateList
	page.Cars = cars.CarList

	utils.GetTemplate("index.html").Execute(w, page)
}
