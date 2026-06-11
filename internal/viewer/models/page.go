package models

type PageData struct {
	Cars          []Car
	Manufacturers []Manufacturer
	Categories    []Categories
	ErrorMessage  string
}

