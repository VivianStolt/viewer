package models

type PageData struct {
	Cars            []Car
	Manufacturers   []Manufacturer
	Categories      []Categories
	Filters         FilterForm
	Comparables     []Car
	SelectedCar     *Car
	ErrorMessage    string
	PageInfo        PaginationInfo
	Recommendations *RecommendData
}

type FilterForm struct {
	Query         string
	MinHP         string
	MaxHP         string
	MinYear       string
	MaxYear       string
	Manufacturers []string
	Categories    []string
	Transmission  string
	Favorites     string
}
