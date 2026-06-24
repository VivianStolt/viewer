package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func (db *Database) CompareHandler(w http.ResponseWriter, r *http.Request) {
	ids := getIDs(r)

	for _, v := range ids {
		log.Println(db.IDMap[v].Name)
	}
}

func getIDs(r *http.Request) (ids []int) {
	r.ParseForm()
	raw := r.FormValue("ids")
	json.Unmarshal([]byte(raw), &ids)
	return
}
