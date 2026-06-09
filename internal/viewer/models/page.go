package models

type PageData struct {
	Cars          []Car
	Manufacturers []Manufacturer
	CarCategories []Categories
	Error         string
}
