package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func (db *Database) CompareHandler(w http.ResponseWriter, r *http.Request) {
	ids := getIDs(r)

	if err := validateIDs(db, ids); err != "" {
		http.Error(w, err, http.StatusBadRequest)
		return
	}
	cars := idToCar(db, ids)

	newest := compareSpec(cars, func(c *models.Car) int { return c.Year })
	mostHP := compareSpec(cars, func(c *models.Car) int { return c.Specifications.Horsepower })

	for _, c := range newest {
		c.Newest = true
	}

	for _, c := range mostHP {
		c.MostHP = true
	}

	comparableList := []models.Car{}
	for _, v := range cars {
		comparableList = append(comparableList, *v)
	}

	page := models.PageData{
		Comparables: comparableList,
	}

	if r.Header.Get("HX-Request") == "true" {
		if err := templates["index.html"].ExecuteTemplate(w, "compare-window", page); err != nil {
			log.Println(err)
			http.Error(w, config.Error500Message, http.StatusInternalServerError)
		}
		return
	}

	db.mu.RLock()
	page.Cars = db.CarList
	page.Manufacturers = db.ManuList
	page.Categories = db.CateList
	db.mu.RUnlock()
	if err := templates["index.html"].Execute(w, page); err != nil {
		log.Println(err)
		http.Error(w, config.Error500Message, http.StatusInternalServerError)
	}
}

func (db *Database) CartHandler(w http.ResponseWriter, r *http.Request) {
	ids := getIDs(r)
	cars := idToCar(db, ids)

	comparableList := []models.Car{}
	for _, v := range cars {
		comparableList = append(comparableList, *v)
	}

	page := models.PageData{
		Comparables: comparableList,
	}

	if err := templates["index.html"].ExecuteTemplate(w, "cart", page); err != nil {
		log.Println(err)
		http.Error(w, config.Error500Message, http.StatusInternalServerError)
	}
}

func getIDs(r *http.Request) (idList []int) {
	idParam := r.FormValue("ids")
	if idParam == "" {
		idParam = r.FormValue("id")
	}

	for id := range strings.SplitSeq(idParam, ",") {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			continue
		}
		idList = append(idList, idInt)
	}
	return
}

func validateIDs(db *Database, ids []int) string {
	if len(ids) > 3 || len(ids) < 2 {
		return "amount of compared cars must be between 2 and 3"
	}

	found := make(map[int]struct{}, len(ids))

	for _, v := range ids {
		_, ok := db.IDMap[v]
		if !ok {
			return "invalid ids"
		}
		if _, ok := found[v]; ok {
			return "duplicate ids"
		}
		found[v] = struct{}{}
	}
	return ""
}

func compareSpec(cars []*models.Car, spec func(c *models.Car) int) []*models.Car {
	var bestCar []*models.Car
	var bestVal int

	for _, v := range cars {
		if spec(v) > bestVal {
			bestVal = spec(v)
			bestCar = []*models.Car{v}
		} else if spec(v) == bestVal {
			bestCar = append(bestCar, v)
		}
	}

	return bestCar
}

func idToCar(db *Database, ids []int) (cars []*models.Car) {
	for _, v := range ids {
		if car, ok := db.IDMap[v]; ok {
			cars = append(cars, car)
		}
	}
	return
}
