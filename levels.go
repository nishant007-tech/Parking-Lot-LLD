package main

import (
	"fmt"
	"sync"
)

type Level struct {
	floor int
	spots []*ParkingSpot
	mu    sync.Mutex
}

func NewLevel(floor int, spots int) Level {
	level := Level{
		floor: floor,
		spots: make([]*ParkingSpot, 0, spots),
	}
	// assign 45% to SMALL, 30% to MEDIUM, 25% to LARGE vehicles
	for i := 0; i < spots; i++ {
		var spot SpotSize
		if i < spots*45/100 {
			spot = SMALL
		} else if i < spots*(45+30)/100 {
			spot = MEDIUM
		} else {
			spot = LARGE
		}
		spotId := fmt.Sprintf("Parking-Spot-%d", i+1)
		level.spots = append(level.spots, NewParkingSpot().WithId(spotId).WithSpotSize(spot))
	}

	return level
}

func (l *Level) ParkVehicle(v Vehicle) *ParkingSpot {
	l.mu.Lock()
	defer l.mu.Unlock()
	// choose first available spot
	for _, spot := range l.spots {
		if spot.isAvailable() && spot.CanVehicleFit(v) {
			if spot.Park(v) {
				return spot
			}
		}
	}
	return nil
}
