package main

import (
	"fmt"
	"sync"
)

type ParkingSpot struct {
	id        string
	spotSize  SpotSize
	vehicle   Vehicle
	available bool
	mu        sync.Mutex
}

// new go functional builder pattern way
func (ps *ParkingSpot) WithId(id string) *ParkingSpot {
	ps.id = id
	return ps
}

// new go functional builder pattern way
func (ps *ParkingSpot) WithSpotSize(spotSize SpotSize) *ParkingSpot {
	ps.spotSize = spotSize
	return ps
}

func NewParkingSpot() *ParkingSpot {
	return &ParkingSpot{
		available: true,
	}
}

func (ps *ParkingSpot) isAvailable() bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.available
}

func (ps *ParkingSpot) CanVehicleFit(v Vehicle) bool {
	requiredSize := v.GetSpotSize()
	return ps.spotSize >= requiredSize
}

func (ps *ParkingSpot) Park(v Vehicle) bool {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.vehicle = v
	ps.available = false
	fmt.Printf("Parked %s in spot %s\n", v.GetLicensePlate(), ps.id)
	return true
}

func (ps *ParkingSpot) RemoveVehicle() {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	ps.vehicle = nil
	ps.available = true
	fmt.Printf("Spot %s is now free\n", ps.id)
}
