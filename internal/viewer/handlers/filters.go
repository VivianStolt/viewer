package handlers

import (
	"net/url"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
)

func filtersFromQuery(q url.Values) []utils.Filter {
	filters := []utils.Filter{}

	if search := q.Get("search"); search != "" {
		filters = append(filters, utils.Search(search))
	}

	if minHP := q.Get("min_hp"); minHP != "" {
		if value, err := strconv.Atoi(minHP); err == nil {
			filters = append(filters, utils.MinHorsepower(value))
		}
	}

	if maxHP := q.Get("max_hp"); maxHP != "" {
		if value, err := strconv.Atoi(maxHP); err == nil {
			filters = append(filters, utils.MaxHorsepower(value))

		}
	}

	return filters
}
