package models

type ManuWeight struct {
	Manufacturer Manufacturer
	Weight       int
}

type RecommendData struct {
	Cars  []Car
	Manufacturer Manufacturer
}
