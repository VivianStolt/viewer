package handlers

import (
	"log"
	"net/http"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func buildCatalogPageData(r *http.Request, cars []models.Car) ([]models.Car, models.PaginationInfo, string) {
	perPageInt := parsePositiveInt(r.URL.Query().Get("per_page"), 12)

	cursor := r.URL.Query().Get("cursor")

	cars, pageInfo, err := PaginateCars(cars, cursor, perPageInt)
	if err != nil {
		log.Println("pagination error:", err)
		return cars, pageInfo, "Unable to paginate cars"
	} else {
		return cars, pageInfo, ""
	}
}

func parsePositiveInt(value string, fallback int) int {
	n, err := strconv.Atoi(value)
	if err != nil || n < 1 {
		return fallback
	}

	return n
}

//Checks if cursor exists and creates it if not. Otherwise finds a new cursor or returns rest of the cars
func PaginateCars(cars []models.Car, cursor string, perPageInt int) ([]models.Car, models.PaginationInfo, error) {
	pagination := models.PaginationInfo{}
	if cursor == "" {
		limit := perPageInt
		if len(cars) < limit {
			limit = len(cars)
		} 
		
		items := cars[:limit]
		if len(cars) > limit {
			pagination.NextCursor = models.EncodeCursor(models.CreateCursor(items[len(items)-1].ID, true))
		}
		return items, pagination, nil
	}

	decodedCursor, err := models.DecodeCursor(cursor)
	if err != nil {
		return nil, models.PaginationInfo{}, err
	}

	index := -1
	for i, car := range cars {
		if car.ID == decodedCursor.ID {
			index = i
			break
		}
	}

	if index == -1 {
		return PaginateCars(cars, "", perPageInt)
	}

	endIndex := index + 1 + perPageInt
	if endIndex > len(cars) {
		endIndex = len(cars) 
	}

	items := cars[:endIndex]

	if endIndex < len(cars) {
		pagination.NextCursor = models.EncodeCursor(models.CreateCursor(items[len(items)-1].ID, true)) 
	}

	return items, pagination, nil
}
