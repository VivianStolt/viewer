package handlers

import (
	"encoding/json"
	"io"
	"log"
	"sort"
	"sync"
	"time"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/config"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/api"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

type Database struct {
	mu       sync.RWMutex // Used to control the state of database.
	IDMap    map[int]*models.Car
	ManuMap  map[int]*models.Manufacturer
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
	defer response.Body.Close()
	if err != nil {
		return err
	}

	if err := json.Unmarshal(body, destination); err != nil {
		return err
	}

	return nil
}

func (db *Database) FetchAllCars() []error {
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		errors []error
	)

	fetch := func(path string, destination any) {
		defer wg.Done()
		if err := db.unmarshalData(path, destination); err != nil {
			mu.Lock()
			errors = append(errors, err)
			mu.Unlock()
		}
	}

	wg.Add(3)
	go fetch("models", &db.CarList)
	go fetch("manufacturers", &db.ManuList)
	go fetch("categories", &db.CateList)
	wg.Wait()

	if len(errors) > 0 {
		return errors
	}
	sort.Slice(db.CarList, func(i, j int) bool {
		return db.CarList[i].ID < db.CarList[j].ID
	})

	// Adding API URL in front for easier fetching (e.g. http://localhost:3000/api/images/corolla.jpg)
	// This should really be remade, there HAS to be something else than LOOPING
	for i := range db.CarList {
		db.CarList[i].Image = config.API + "images/" + db.CarList[i].Image
	}

	return nil
}

func (db *Database) attachCarRelations() {
	db.ManuMap = make(map[int]*models.Manufacturer, len(db.ManuList))
	for _, manufacturer := range db.ManuList {
		db.ManuMap[manufacturer.ID] = &manufacturer
	}

	categoryByID := make(map[int]models.Categories, len(db.CateList))
	for _, category := range db.CateList {
		categoryByID[category.ID] = category
	}

	db.IDMap = make(map[int]*models.Car, len(db.CarList))
	for i := range db.CarList {
		if manufacturer, ok := db.ManuMap[db.CarList[i].ManufacturerId]; ok {
			db.CarList[i].Manufacturer = *manufacturer
		}
		if category, ok := categoryByID[db.CarList[i].CategoryId]; ok {
			db.CarList[i].Categories = category
		}

		db.IDMap[db.CarList[i].ID] = &db.CarList[i]
	}
}

func (db *Database) UpdateDB() []error {
	db.mu.Lock() // Blocks all others access to database until it's updated.
	defer db.mu.Unlock()

	if errors := db.FetchAllCars(); len(errors) > 0 {
		return errors
	}

	db.attachCarRelations()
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

// I don't like this at all, looping has taken me over.
func markFavorited(carList []models.Car, favorites map[int]struct{}) []models.Car {
	favorited := make([]models.Car, len(carList))

	for i, car := range carList {
		if _, ok := favorites[car.ID]; ok {
			car.IsFavorited = true
		}
		favorited[i] = car
	}

	return favorited
}
