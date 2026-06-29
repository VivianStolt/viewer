package models

import "strconv"

type Car struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	ManufacturerId int            `json:"manufacturerId"`
	CategoryId     int            `json:"categoryId"`
	Year           int            `json:"year"`
	Specifications Specifications `json:"specifications"`
	Manufacturer   Manufacturer
	Categories     Categories
	Image          string `json:"image"`
	Newest         bool
	MostHP         bool
	IsFavorited    bool
}

type Specifications struct {
	Engine       string `json:"engine"`
	Horsepower   int    `json:"horsepower"`
	Transmission string `json:"transmission"`
	Drivetrain   string `json:"drivetrain"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Country      string `json:"country"`
	FoundingYear int    `json:"foundingYear"`
}

type Categories struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (c Car) GetID() string {
	return strconv.Itoa(c.ID)
}

func (m Manufacturer) GetID() string {
	return strconv.Itoa(m.ID)
}

func (c Categories) GetID() string {
	return strconv.Itoa(c.ID)
}
