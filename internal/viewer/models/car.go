package models

type Car struct {
	Id int
    Name string
    ManufacturerId int
    CategoryId int
    Year int
    Specifications Specifications
    Image string
}

type Specifications struct {
    Engine string
    Horsepower int
	Transmission string
	Drivetrain string
}

type Manufacturer struct {
    Id int
    Name string
    Country string
    FoundingYear int
}


type Categories struct {
    Id int
    Name string
}


