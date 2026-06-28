package handlers

import (
	"net/http"
	"strconv"
	"strings"
)

func AddFavorite(w http.ResponseWriter, r *http.Request) {
	favorites := GetFavorites(r)
	carID, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	newFavorite := false
	if _, ok := favorites[carID]; ok {
		delete(favorites, carID)
	} else {
		favorites[carID] = struct{}{}
		newFavorite = true
	}

	idList := make([]string, 0, len(favorites))
	for id := range favorites {
		idList = append(idList, strconv.Itoa(id))
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "favorites",
		Value:  strings.Join(idList, ","),
		Path:   "/",
		MaxAge: 2592000, // Cookies persist for 2592000 seconds = 30 days.
	})

	if newFavorite {
		templates["index.html"].ExecuteTemplate(w, "favorite-icon", nil)
	} else {
		templates["index.html"].ExecuteTemplate(w, "unfavorite-icon", nil)
	}
}

func GetFavorites(r *http.Request) map[int]struct{} {
	favorites := make(map[int]struct{})

	c, err := r.Cookie("favorites")
	if err != nil || c.Value == "" {
		return favorites
	}

	for idStr := range strings.SplitSeq(c.Value, ",") {
		if id, err := strconv.Atoi(idStr); err == nil { // IsNumber only supported singular digits :(
			favorites[id] = struct{}{}
		}
	}
	return favorites
}
