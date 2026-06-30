package main

import (
	"parking-lot/vehicle"
	"strconv"
	"sync"
)

var (
	parkingLotInstance *ParkingLot
	once               = &sync.Once{}
)

type ParkingLot struct {
	Floors []*ParkingFloor
}

func NewParkingLot(floorCount int) *ParkingLot {
	floors := make([]*ParkingFloor, 0)
	for i := 0; i < floorCount; i++ {
		floorId := "F" + strconv.Itoa(i)
		floors = append(floors, NewParkingFloor(floorId))
	}
	return &ParkingLot{
		Floors: floors,
	}
}

func GetParkingLotInstance(floorCount int) *ParkingLot {
	once.Do(func() {
		parkingLotInstance = NewParkingLot(floorCount)
	})
	return parkingLotInstance
}

func (pl *ParkingLot) ParkVehicle(vehicle *vehicle.Vehicle) bool {
	for _, floor := range pl.Floors {
		if floor.ParkVehicle(vehicle) {
			return true
		}
	}
	return false
}
