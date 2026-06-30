package main

import (
	"fmt"
	"parking-lot/vehicle"
)

func main() {
	parkingLot := GetParkingLotInstance(3)

	bike1 := vehicle.NewBike("B1")
	car1 := vehicle.NewCar("C1")

	if parkingLot.ParkVehicle(&bike1.Vehicle) {
		fmt.Println("Bike parked successfully")
	} else {
		fmt.Println("Failed to park bike")
	}

	if parkingLot.ParkVehicle(&car1.Vehicle) {
		fmt.Println("Car parked successfully")
	} else {
		fmt.Println("Failed to park car")
	}
}
