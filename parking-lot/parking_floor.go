package main

import (
	"parking-lot/vehicle"
	"strconv"
)

const (
	BikeSpotCount = 10
	CarSpotCount  = 20
)

type ParkingFloor struct {
	FloorId      string
	ParkingSpots []*ParkingSpot
}

func NewParkingFloor(floorId string) *ParkingFloor {
	parkingSpots := make([]*ParkingSpot, 0)
	for i := 0; i < BikeSpotCount; i++ {
		spotId := floorId + "_B" + strconv.Itoa(i)
		parkingSpots = append(parkingSpots, NewParkingSpot(spotId, vehicle.BikeType))
	}
	for i := 0; i < CarSpotCount; i++ {
		spotId := floorId + "_C" + strconv.Itoa(i)
		parkingSpots = append(parkingSpots, NewParkingSpot(spotId, vehicle.CarType))
	}

	return &ParkingFloor{
		FloorId:      floorId,
		ParkingSpots: parkingSpots,
	}
}

func (pf *ParkingFloor) ParkVehicle(vehicle *vehicle.Vehicle) bool {
	for _, spot := range pf.ParkingSpots {
		if spot.SpotType == vehicle.Vtype && !spot.Occupied {
			return spot.ParkVehicle(vehicle)
		}
	}
	return false
}
