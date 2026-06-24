package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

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
	for _, v := range newest {
		log.Println(v.Name)
	}
}

func getIDs(r *http.Request) (idList []int) {
	for id := range strings.SplitSeq(r.FormValue("ids"), ",") {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			log.Println(err)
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
		cars = append(cars, db.IDMap[v])
	}
	return
}
