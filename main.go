package main

import (
	
	mau "gitea.kood.tech/jerejuhanimeskanen/viewer/internal/viewer/handlers"
)

func main() {
	cars := &mau.Cars{}
	cars.FetchAllCars()
	// if err := mau.Run(); err != nil {
	// 	log.Fatal(err)
	// }
}

