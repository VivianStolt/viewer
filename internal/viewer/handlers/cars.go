package handlers

import (
	"encoding/json"
	"io"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/api"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

type Database struct {
	CarList  []models.Car
	ManuList []models.Manufacturer
	CateList []models.Categories
}

func (db *Database) unmarshalData(path string, destination any) error {
	var response, err = api.FetchApi(path)
	if err != nil {
		return err
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if err := json.Unmarshal(body, destination); err != nil {
		return err
	}

	return nil
}

func (db *Database) fetchAllCars() error {
	if err := db.unmarshalData("models", &db.CarList); err != nil {
		return err
	}

	// Adding API URL in front for easier fetching (e.g. http://localhost:3000/api/images/corolla.jpg)
	for i := range db.CarList {
		db.CarList[i].Image = config.API + "images/" + db.CarList[i].Image
	}

	if err := db.unmarshalData("manufacturers", &db.ManuList); err != nil {
		return err
	}

	if err := db.unmarshalData("categories", &db.CateList); err != nil {
		return err
	}
	return nil
}

func (db *Database) attachCarRelations() {
	manufacturerByID := make(map[int]models.Manufacturer, len(db.ManuList))
	for _, manufacturer := range db.ManuList {
		manufacturerByID[manufacturer.Id] = manufacturer
	}

	categoryByID := make(map[int]models.Categories, len(db.CateList))
	for _, category := range db.CateList {
		categoryByID[category.Id] = category
	}

	for i := range db.CarList {
		if manufacturer, ok := manufacturerByID[db.CarList[i].ManufacturerId]; ok {
			db.CarList[i].Manufacturer = manufacturer
		}
		if category, ok := categoryByID[db.CarList[i].CategoryId]; ok {
			db.CarList[i].Categories = category
		}
	}
}

func (db *Database) UpdateDB() error {
	if err := db.fetchAllCars(); err != nil {
		return err
	}

	db.attachCarRelations()
	return nil
}
