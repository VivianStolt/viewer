package handlers

import (
	"log"
	"net/http"
	"strconv"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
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

func GetPaginatedQuery(cars []models.Car, pointsNext bool, cursor string) ([]models.Car, bool, error) {

	if cursor == "" {
		return cars, pointsNext, nil
	}

	decodedCursor, err := models.DecodeCursor(cursor)
	if err != nil {
		return nil, pointsNext, err
	}

	cars = utils.WhereByCursorID(cars, decodedCursor, decodedCursor.PointsNext)

	return cars, decodedCursor.PointsNext, nil
}

func PaginateCars(cars []models.Car, cursor string, perPageInt int) ([]models.Car, models.PaginationInfo, error) {

	paginatedQuery, _, err := GetPaginatedQuery(cars, true, cursor)
	if err != nil {
		return nil, models.PaginationInfo{}, err
	}

	if len(paginatedQuery) > perPageInt+1 {
		paginatedQuery = paginatedQuery[:perPageInt+1]
	}

	hasMore := len(paginatedQuery) > perPageInt
	items := paginatedQuery
	if hasMore {
		items = paginatedQuery[:perPageInt]
	}

	pagination := models.PaginationInfo{}
	if hasMore && len(items) > 0 {
		pagination.NextCursor = models.EncodeCursor(models.CreateCursor(items[len(items)-1].ID, true))
	}

	return items, pagination, nil
}
