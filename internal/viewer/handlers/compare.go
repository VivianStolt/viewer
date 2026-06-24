package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
)

func (db *Database) CompareHandler(w http.ResponseWriter, r *http.Request) {
	ids := getIDs(r)

	if len(ids) > 3 || len(ids) < 2 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	for _, v := range ids {
		car, ok := db.IDMap[v]
		if !ok {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		log.Println(car.Name)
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
