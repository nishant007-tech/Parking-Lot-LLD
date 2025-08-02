package main

import "fmt"

type Bike struct {
	licensePlate string
}

func (b *Bike) GetVehicleType() VehicleType {
	return BIKE
}
func (b *Bike) GetLicensePlate() string {
	return b.licensePlate
}

func (b *Bike) GetSpotSize() SpotSize {
	return SMALL
}

type Car struct {
	licensePlate string
}

func (c *Car) GetVehicleType() VehicleType {
	return CAR
}
func (c *Car) GetLicensePlate() string {
	return c.licensePlate
}

func (c *Car) GetSpotSize() SpotSize {
	return MEDIUM
}

type Truck struct {
	licensePlate string
}

func (t *Truck) GetVehicleType() VehicleType {
	return TRUCK
}
func (t *Truck) GetLicensePlate() string {
	return t.licensePlate
}

func (t *Truck) GetSpotSize() SpotSize {
	return LARGE
}

// vehicle factory

type VehicleFactory struct{}

func (vf *VehicleFactory) CreateVehicle(vehicleType VehicleType, license string) Vehicle {
	fmt.Printf("Creation new vehicle: %s\n", vehicleType.string())
	switch vehicleType {
	case BIKE:
		return &Bike{licensePlate: license}
	case CAR:
		return &Bike{licensePlate: license}
	case TRUCK:
		return &Bike{licensePlate: license}
	default:
		return nil
	}
}
