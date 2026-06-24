package handlers

import (
	"sort"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/utils"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func GetPaginatedQuery(query []models.Car, pointsNext bool, cursor string, sortOrder string) ([]models.Car, bool, error) {
	if sortOrder == "" {
		sortOrder = "desc"
	}

	sort.Slice(query, func(i, j int) bool {
		if sortOrder == "asc" {
			return query[i].Id < query[j].Id
		}
		return query[i].Id > query[j].Id
	})

	if cursor != "" {
		decodedCursor, err := models.DecodeCursor(cursor)
		if err != nil {
			return nil, pointsNext, err
		}

		pointsNext = decodedCursor["points_next"] == true

		query = utils.WhereByCursorID(query, decodedCursor, pointsNext, sortOrder)
	}
	return query, pointsNext, nil
}

func PaginateCars(query []models.Car, cursor string, sortOrder string, perPageInt int) ([]models.Car, models.PaginationInfo, error) {
	if perPageInt < 1 {
		perPageInt = 10
	}

	paginatedQuery, _, err := GetPaginatedQuery(query, true, cursor, sortOrder)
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
		pagination.NextCursor = models.EncodeCursor(models.CreateCursor(items[len(items)-1].GetID(), true))
	}

	return items, pagination, nil
}
