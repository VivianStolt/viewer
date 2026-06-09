package handlers

import (
	"encoding/json"
	"io"

	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/api"
	car "gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
)

type Cars struct {
	CarList  []car.Car
	ManuList []car.Manufacturer
	CateList []car.Categories
	Id       int
}

type Decoded interface {
}

func (db *Cars) FetchAllCars(path string, destination any) error {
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
