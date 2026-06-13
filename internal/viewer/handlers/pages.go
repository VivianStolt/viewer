package handlers

import (
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	cars := &Database{}
	page := models.PageData{}
	if r.URL.Path != "/" {
		http.Redirect(w, r, "/", http.StatusPermanentRedirect)
		return
	}

	if err := cars.FetchAllCars(); err != nil {
		utils.ErrorWhileFetching(page, w)
	}

	cars.AttachCarRelations()

	page.Manufacturers = cars.ManuList
	page.Categories = cars.CateList
	page.Cars = cars.CarList

	utils.GetTemplate("index.html").Execute(w, page)
}
