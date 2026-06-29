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

	if q.Get("fav") == "true" {
		filters = append(filters, utils.Favorites())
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

	if minYear := q.Get("min_year"); minYear != "" {
		if value, err := strconv.Atoi(minYear); err == nil {
			filters = append(filters, utils.MinYear(value))
		}
	}

	if maxYear := q.Get("max_year"); maxYear != "" {
		if value, err := strconv.Atoi(maxYear); err == nil {
			filters = append(filters, utils.MaxYear(value))
		}
	}

	if ids := q["manufacturer"]; len(ids) > 0 {
		var selected []utils.Filter
		for _, s := range ids {
			if id, err := strconv.Atoi(s); err == nil {
				selected = append(selected, utils.ManufacturerId(id))
			}
		}
		if len(selected) > 0 {
			filters = append(filters, utils.Any(selected...))
		}
	}

	if ids := q["category"]; len(ids) > 0 {
		var selected []utils.Filter
		for _, s := range ids {
			if id, err := strconv.Atoi(s); err == nil {
				selected = append(selected, utils.CategoriesId(id))
			}
		}
		if len(selected) > 0 {
			filters = append(filters, utils.Any(selected...))
		}
	}

	if trans := q.Get("transmission"); trans != "" && trans != "any" {
		filters = append(filters, utils.Transmission(trans)) // depending on which package-name function is (?)
	}

	return filters
}

func hasActiveFilters(q url.Values) bool {
	return q.Get("search") != "" ||
		q.Get("transmission") != "" && q.Get("transmission") != "any" ||
		len(q["manufacturer"]) > 0 ||
		len(q["category"]) > 0 ||
		q.Get("fav") == "true" ||
		q.Has("min_hp") ||
		q.Has("max_hp") ||
		q.Has("min_year") ||
		q.Has("max_year")
}
