package handlers

import (
	"fmt"
	car "gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/models"
	"gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/api"
	"io"
)

type Cars struct {
	CarList []car.Car
	Id int
}


func (db *Cars) FetchAllCars() ([]car.Car, error) {
	var response, err = api.FetchApi("models") 
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	fmt.Println(string(body))
	return nil, nil
}