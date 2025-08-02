package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Parking Lot System Demo ===")

	parkingLot := GetParkingLot()

	// 2. Add levels
	level1 := NewLevel(1, 20)
	level2 := NewLevel(2, 20)
	parkingLot.AddLevel(&level1)
	parkingLot.AddLevel(&level2)

	// vehicles (Factory Pattern)
	factory := &VehicleFactory{}
	bike := factory.CreateVehicle(BIKE, "B-123")
	car1 := factory.CreateVehicle(CAR, "C-456")
	car2 := factory.CreateVehicle(CAR, "C-789")
	truck := factory.CreateVehicle(TRUCK, "B-111")

	fmt.Println("\n--- Parking Vehicles ---")

	// 4. Park vehicles
	ticket1 := parkingLot.ParkVehicle(bike)
	ticket2 := parkingLot.ParkVehicle(car1)
	ticket3 := parkingLot.ParkVehicle(car2)
	ticket4 := parkingLot.ParkVehicle(truck)

	fmt.Println("\n--- Simulating 2 hour parking ---")
	time.Sleep(10 * time.Second) // In real system, this would be actual hours

	fmt.Println("\n--- Exiting Vehicles ---")
	if ticket1 != nil {
		// Pay with upi
		upi := NewUPIPayment("upi@123", "12334") // Giving $10
		fee := parkingLot.ExitVehicle(ticket1.id, upi)
		if fee > 0 {
			fmt.Printf("Bike exit completed. Fee: $%.2f\n", fee)
		}
	}

	if ticket2 != nil {
		// Pay with upi
		upi := NewUPIPayment("upi@123", "12334") // Giving $10
		fee := parkingLot.ExitVehicle(ticket2.id, upi)
		if fee > 0 {
			fmt.Printf("Car exit completed. Fee: $%.2f\n", fee)
		}
	}

	if ticket3 != nil {
		// Pay with upi
		upi := NewUPIPayment("upi@123", "12334") // Giving $10
		fee := parkingLot.ExitVehicle(ticket3.id, upi)
		if fee > 0 {
			fmt.Printf("Car exit completed. Fee: $%.2f\n", fee)
		}
	}

	// 7. Demonstrate payment failure
	fmt.Println("\n--- Payment Failure Demo ---")
	if ticket4 != nil {
		// Try to pay with insufficient cash
		paymentMethod := NewUPIPayment("upi@fail", "12334") // Only $2 for $4 fee
		fee := parkingLot.ExitVehicle(ticket4.id, paymentMethod)
		if fee < 0 {
			fmt.Println("Trying again with sufficient cash...")
			paymentMethod := NewUPIPayment("upi@23413", "12334")
			fee = parkingLot.ExitVehicle(ticket4.id, paymentMethod)
			if fee > 0 {
				fmt.Printf("Bus exit completed. Fee: $%.2f\n", fee)
			}
		}
	}

	// 8. Park another vehicle in freed spot
	fmt.Println("\n--- Parking New Vehicle ---")
	newCar := factory.CreateVehicle(CAR, "C-999")
	newTicket := parkingLot.ParkVehicle(newCar)
	if newTicket != nil {
		fmt.Println("Successfully parked new car")
	}

	fmt.Println("\n=== Key Design Patterns Used ===")
	fmt.Println("1. Singleton Pattern: ParkingLot")
	fmt.Println("2. Factory Pattern: VehicleFactory")
	fmt.Println("3. Strategy Pattern: PaymentMethod (Cash, CreditCard, UPI)")
	fmt.Println("4. Clean implementation with payment processing")

}
