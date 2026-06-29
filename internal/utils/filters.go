package utils

import (
	"strconv"
	"strings"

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
	terms := strings.Fields(strings.ToLower(q))
	return func(car models.Car) bool {
		haystack := strings.ToLower(strings.Join([]string{
			car.Name,
			strconv.Itoa(car.Year),
			car.Specifications.Engine,
			car.Specifications.Transmission,
			car.Specifications.Drivetrain,
		}, " "))
		for _, t := range terms {
			if !strings.Contains(haystack, t) {
				return false
			}
		}
		return true
	}
}

func Favorites() Filter {
	return func(car models.Car) bool { return car.IsFavorited }
}

func ManufacturerId(id int) Filter {
	return func(car models.Car) bool { return car.Manufacturer.ID == id }
}

func CategoriesId(id int) Filter {
	return func(car models.Car) bool { return car.Categories.ID == id }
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
