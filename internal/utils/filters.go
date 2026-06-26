package utils

import (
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

func Any(filters ...Filter) Filter {
	return func(car models.Car) bool {
		for _, filter := range filters {
			if filter(car) {
				return true
			}
		}
		return false
	}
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

func ManufacturerId(id int) Filter {
	return func(car models.Car) bool { return car.Manufacturer.Id == id }
}

func CategoriesId(id int) Filter {
	return func(car models.Car) bool { return car.Categories.Id == id }
}

func MinHorsepower(hp int) Filter {
	return func(car models.Car) bool { return car.Specifications.Horsepower >= hp }
}

func MaxHorsepower(hp int) Filter {
	return func(car models.Car) bool { return car.Specifications.Horsepower <= hp }
}

func MinYear(year int) Filter {
	return func(car models.Car) bool { return car.Year >= year }
}

func MaxYear(year int) Filter {
	return func(car models.Car) bool { return car.Year <= year }
}

func Transmission(t string) Filter {
	t = strings.ToLower(strings.TrimSpace(t))
	return func(car models.Car) bool {
		if t == "" || t == "any" {
			return true
		}

		return strings.Contains(strings.ToLower(car.Specifications.Transmission), t)
	}
}
