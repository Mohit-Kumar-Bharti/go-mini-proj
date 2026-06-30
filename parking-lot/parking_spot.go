package main

import (
	"parking-lot/vehicle"
	"sync"
)

type ParkingSpot struct {
	SpotId         string
	SpotType       vehicle.VehicleType
	Occupied       bool
	CurrentVehicle *vehicle.Vehicle
	lock           sync.Mutex
}

func NewParkingSpot(spotId string, spotType vehicle.VehicleType) *ParkingSpot {
	return &ParkingSpot{
		SpotId:   spotId,
		SpotType: spotType,
		Occupied: false,
		lock:     sync.Mutex{},
	}
}

func (ps *ParkingSpot) ParkVehicle(vehicle *vehicle.Vehicle) bool {
	ps.lock.Lock()
	defer ps.lock.Unlock()

	if ps.Occupied {
		return false
	}
	ps.Occupied = true
	ps.CurrentVehicle = vehicle
	return true
}

func (ps *ParkingSpot) UnparkVehicle() bool {
	ps.lock.Lock()
	defer ps.lock.Unlock()

	if !ps.Occupied {
		return false
	}
	ps.Occupied = false
	ps.CurrentVehicle = nil
	return true
}
