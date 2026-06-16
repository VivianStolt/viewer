package handlers

import (
	"encoding/json"
	"io"
	"log"
	"sync"
	"time"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/api"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

type Database struct {
	mu       sync.RWMutex // Used to control the state of database.
	CarList  []models.Car
	ManuList []models.Manufacturer
	CateList []models.Categories
}

func (db *Database) UnmarshalData(path string, destination any) error {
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

func (db *Database) FetchAllCars() error {
	if err := db.UnmarshalData("models", &db.CarList); err != nil {
		return err
	}

	// Adding API URL in front for easier fetching (e.g. http://localhost:3000/api/images/corolla.jpg)
	for i := range db.CarList {
		db.CarList[i].Image = config.API + "images/" + db.CarList[i].Image
	}

	if err := db.UnmarshalData("manufacturers", &db.ManuList); err != nil {
		return err
	}

	if err := db.UnmarshalData("categories", &db.CateList); err != nil {
		return err
	}
	return nil
}

func (db *Database) AttachCarRelations() {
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
	db.mu.Lock() // Blocks all others access to database until it's updated.
	defer db.mu.Unlock()

	if err := db.FetchAllCars(); err != nil {
		return err
	}

	db.AttachCarRelations()
	return nil
}

func SyncDB(db *Database) {
	for {
		if err := db.UpdateDB(); err != nil {
			log.Println(config.UnableToFetchError)
		}

		time.Sleep(60 * time.Second)
	}
}
