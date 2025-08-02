package main

import "time"

type VehicleType int
type SpotSize int

const (
	BIKE VehicleType = iota
	CAR
	TRUCK
)

const (
	SMALL SpotSize = iota
	MEDIUM
	LARGE
)

func (vehicleType VehicleType) string() string {
	switch vehicleType {
	case BIKE:
		return "BIKE"
	case CAR:
		return "CAR"
	case TRUCK:
		return "TRUCK"
	default:
		return "UNKNOWN"
	}
}
func (size SpotSize) string() string {
	switch size {
	case SMALL:
		return "SMALL"
	case MEDIUM:
		return "MEDIUM"
	case LARGE:
		return "LARGE"
	default:
		return "UNKNOWN"
	}
}

type Vehicle interface {
	GetVehicleType() VehicleType
	GetLicensePlate() string
	GetSpotSize() SpotSize
}

type Ticket struct {
	id          string
	fee         float64
	ticketPrice float64
	vehicleType VehicleType
	vehicle     Vehicle
	spotSize    SpotSize
	parkingSpot *ParkingSpot
	entryTime   time.Time
	exitTime    time.Time
}
