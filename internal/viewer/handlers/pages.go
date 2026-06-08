package handlers

import (
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		utils.GetTemplate("404.html").Execute(w, nil)
		return
	}

	utils.GetTemplate("index.html").Execute(w, nil)
}
