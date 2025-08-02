package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ParkingLot struct {
	levels           []*Level
	tickets          map[string]*Ticket
	ticketCount      int
	hourlyRate       float64
	paymentProcessor PaymentProcessor
	mu               sync.Mutex
}

var (
	instance *ParkingLot
	once     sync.Once
)

func GetParkingLot() *ParkingLot {
	once.Do(func() {
		instance = &ParkingLot{
			levels:           make([]*Level, 0),
			tickets:          make(map[string]*Ticket),
			hourlyRate:       50, // 50 Rs per hour
			paymentProcessor: PaymentProcessor{},
		}
		fmt.Println("ParkingLot instance created")
	})
	return instance
}

func (pl *ParkingLot) AddLevel(level *Level) {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	pl.levels = append(pl.levels, level)
}

func (pl *ParkingLot) ParkVehicle(v Vehicle) *Ticket {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	// loop over each level and get the available, fit spotSize
	for _, level := range pl.levels {
		spot := level.ParkVehicle(v)
		if spot != nil { // spot assinged
			id := uuid.New()
			ticket := &Ticket{
				id:          id.String(),
				vehicleType: v.GetVehicleType(),
				spotSize:    v.GetSpotSize(),
				vehicle:     v,
				parkingSpot: spot,
				entryTime:   time.Now(),
			}
			pl.tickets[ticket.id] = ticket
			fmt.Printf("Ticket %s issued for vehicle %s\n", ticket.id, v.GetLicensePlate())
			return ticket
		}
	}
	fmt.Println("Parking lot is full!")
	return nil
}

func (pl *ParkingLot) ExitVehicle(ticketID string, paymentMethod PaymentMethod) float64 {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	ticket, exists := pl.tickets[ticketID]
	if !exists {
		fmt.Println("Invalid ticket!")
		return -1
	}
	now := time.Now()
	ticket.exitTime = now
	duration := now.Sub(ticket.entryTime).Hours()
	if duration < 1 {
		duration = 1 // Minimum 1 hour
	}

	ticket.fee = duration * pl.hourlyRate
	// Process payment
	if !pl.paymentProcessor.ProcessPayment(ticket, paymentMethod, ticket.fee) {
		fmt.Println("Payment failed! Vehicle cannot exit.")
		return -1
	}
	ticket.parkingSpot.RemoveVehicle()

	delete(pl.tickets, ticketID)

	fmt.Printf("Vehicle %s exited successfully\n", ticket.vehicle.GetLicensePlate())
	return ticket.fee

}
