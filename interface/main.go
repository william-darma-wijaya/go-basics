package main

import "fmt"

type Vehicle interface {
	GetName() string
	GetMaxSpeed() int
	Drive()
}

type Ferrari struct {
	Name     string
	MaxSpeed int
}

func (car *Ferrari) GetName() string {
	return car.Name
}
func (car *Ferrari) GetMaxSpeed() int {
	return car.MaxSpeed
}
func (car *Ferrari) Drive() {
	fmt.Printf("On my way with a %s!\n", car.GetName())
}

type Ducati struct {
	Name     string
	MaxSpeed int
}

func (bike *Ducati) GetName() string {
	return bike.Name
}
func (bike *Ducati) GetMaxSpeed() int {
	return bike.MaxSpeed
}
func (bike *Ducati) Drive() {
	fmt.Printf("On my way with a %s!", bike.GetName())
}

func PrintSpecifications(vehicle Vehicle) {
	fmt.Printf("%s:\n", vehicle.GetName())
	fmt.Printf("- Max Speed: %d km/h\n", vehicle.GetMaxSpeed())
	fmt.Println("")
}

func OnTheWay(vehicle Vehicle) {
	vehicle.Drive()
}

func main() {
	ferrari := Ferrari{
		Name:     "Ferrari",
		MaxSpeed: 350,
	}
	ducati := Ducati{
		Name:     "Ducati",
		MaxSpeed: 200,
	}

	PrintSpecifications(&ferrari)
	PrintSpecifications(&ducati)
	OnTheWay(&ferrari)
}
