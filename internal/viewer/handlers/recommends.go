package handlers

import (
	"log"
	"net/http"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

func getRecommendations(r *http.Request, db *Database) models.RecommendData {
	favs := GetFavorites(r)
	recommendedManu := getPreferredManu(db, favs)

	if recommendedManu == nil {
		log.Println("randomizer logic here!!")
		return models.RecommendData{
			Cars: nil,
			Manufacturer: models.Manufacturer{},
		}
	}

	recommendations := make([]models.Car, 0, 3)

	for _, car := range db.CarList {
		if _, favorited := favs[car.ID]; favorited { // Not recommending a favorited car
			continue
		}

		if car.Manufacturer == *recommendedManu {
			recommendations = append(recommendations, car)
		}

		if len(recommendations) == 3 {
			break
		}
	}

	return models.RecommendData{
		Cars: recommendations,
		Manufacturer: *recommendedManu,
	}
}

func getPreferredManu(db *Database, favs map[int]struct{}) *models.Manufacturer {

	if len(favs) == 0 {
		return nil
	}

	favCount := make(map[int]int)
	for i := range favs {
		favCount[db.IDMap[i].Manufacturer.ID]++
	}

	mostWeightCount := 0
	mostWeightManu := &models.Manufacturer{}
	for id, weight := range favCount {
		if weight > mostWeightCount {
			mostWeightManu = &db.IDMap[id].Manufacturer
			mostWeightCount = weight
		}
	}

	return mostWeightManu
}
