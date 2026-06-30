package vehicle

type VehicleType string

const (
	BikeType VehicleType = "Bike"
	CarType  VehicleType = "Car"
)

type Vehicle struct {
	Id    string
	Vtype VehicleType
}

func NewVehicle(id string, vtype VehicleType) *Vehicle {
	return &Vehicle{
		Id:    id,
		Vtype: vtype,
	}
}

type Car struct {
	Vehicle
}

func NewCar(id string) *Car {
	return &Car{
		Vehicle: *NewVehicle(id, CarType),
	}
}

type Bike struct {
	Vehicle
}

func NewBike(id string) *Bike {
	return &Bike{
		Vehicle: *NewVehicle(id, BikeType),
	}
}
