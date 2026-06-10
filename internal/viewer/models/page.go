package models

type PageData struct {
	Cars          []Car
	Manufacturers []Manufacturer
	Categories    []Categories
	ErrorMessage  string
}

// data:= map[string]any{"Cars": []Car, "Manufacturers": []Manufacturer}
