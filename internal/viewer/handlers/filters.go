package handlers

import (
	"net/url"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
)

func filtersFromQuery(q url.Values) []utils.Filter {
	filters := []utils.Filter{}

	//Lisää Search function listalle joka menee painaa duunii ettii niit oikeit autoi
	if search := q.Get("search"); search != "" {
		filters = append(filters, utils.Search(search))
	}

	//Tänne voi lisätä omii filttereit vähä ku toi searchi tos ylhääl ja lisää vaan säiliöön messii ^ :3

	return filters
}
