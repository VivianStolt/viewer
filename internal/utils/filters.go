package utils

import (
	"strconv"
	"strings"

	"github.com/lithammer/fuzzysearch/fuzzy"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

type Filter func(models.Car) bool

func Apply(cars []models.Car, filters ...Filter) []models.Car {
	if len(filters) == 0 {
		return cars
	}

	var out []models.Car
	for _, car := range cars {
		matched := true
		for _, filter := range filters {
			if !filter(car) {
				matched = false
				break
			}
		}

		if matched {
			out = append(out, car)
		}
	}
	return out
}

func Search(q string) Filter {
	q = strings.ToLower(strings.TrimSpace(q))
	return func(car models.Car) bool {
		carNameLower := strings.ToLower(car.Name)
		searchWords := strings.Split(strings.ToLower(q), " ")
		for _, searchWord := range searchWords {
			if !fuzzy.Match(searchWord, carNameLower) {
				return false
			}
		}
		return true
	}
}

// It filters only by id and intentionally ignores created_at.
func WhereByCursorID(cars []models.Car, cursor models.Cursor, pointsNext bool, sortOrder string) []models.Car {
	rawID, ok := cursor["id"]
	if !ok {
		return cars
	}

	cursorID, ok := cursorIDAsInt(rawID)
	if !ok {
		return cars
	}

	shouldGoGreater := (pointsNext && sortOrder == "asc") || (!pointsNext && sortOrder == "desc")

	if shouldGoGreater {
		return Apply(cars, func(car models.Car) bool {
			return car.Id > cursorID
		})
	}

	return Apply(cars, func(car models.Car) bool {
		return car.Id < cursorID
	})
}

func cursorIDAsInt(v any) (int, bool) {
	switch t := v.(type) {
	case int:
		return t, true
	case int64:
		return int(t), true
	case float64:
		return int(t), true
	case string:
		n, err := strconv.Atoi(t)
		if err != nil {
			return 0, false
		}
		return n, true
	default:
		return 0, false
	}
}
