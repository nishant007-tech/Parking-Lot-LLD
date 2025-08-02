# Parking Lot System - Low Level Design

A comprehensive parking lot management system implemented in Go, demonstrating multiple design patterns and concurrent programming concepts.

## System Overview

This parking lot system manages vehicle parking across multiple levels with different spot sizes, processes payments through various methods, and maintains thread-safe operations throughout the system.

### Key Features

- **Multi-level parking structure** with configurable spot distributions
- **Multiple vehicle types** (Bike, Car, Truck) with appropriate spot size requirements
- **Payment processing** with different payment methods (UPI)
- **Thread-safe operations** using mutexes and Go concurrency patterns
- **Ticket-based parking** with automatic fee calculation
- **Real-time spot availability** tracking

## Architecture

### Core Components

1. **ParkingLot** (`parking-lot.go`): Main system controller implementing Singleton pattern
2. **Level** (`levels.go`): Represents parking floors with spot management
3. **ParkingSpot** (`parking-spot.go`): Individual parking spaces with Builder pattern
4. **Vehicle Types** (`vehicles.go`): Different vehicle implementations with Factory pattern
5. **Payment System** (`payment.go`): Payment processing with Strategy pattern
6. **Models** (`models.go`): Core data structures and interfaces

## Design Patterns Implemented

### 1. Singleton Pattern
**Location**: `parking-lot.go:25-36`

The ParkingLot uses the Singleton pattern to ensure only one instance exists throughout the application lifecycle.

```go
var (
    instance *ParkingLot
    once     sync.Once
)

func GetParkingLot() *ParkingLot {
    once.Do(func() {
        instance = &ParkingLot{
            levels:           make([]*Level, 0),
            tickets:          make(map[string]*Ticket),
            hourlyRate:       50,
            paymentProcessor: PaymentProcessor{},
        }
    })
    return instance
}
```

**Benefits**:
- Centralized parking lot management
- Thread-safe initialization using `sync.Once`
- Global access point for parking operations

### 2. Factory Pattern
**Location**: `vehicles.go:52-66`

The VehicleFactory creates different types of vehicles based on the vehicle type parameter.

```go
type VehicleFactory struct{}

func (vf *VehicleFactory) CreateVehicle(vehicleType VehicleType, license string) Vehicle {
    switch vehicleType {
    case BIKE:
        return &Bike{licensePlate: license}
    case CAR:
        return &Car{licensePlate: license}
    case TRUCK:
        return &Truck{licensePlate: license}
    default:
        return nil
    }
}
```

**Benefits**:
- Encapsulates object creation logic
- Easy to extend with new vehicle types
- Consistent interface for vehicle creation

### 3. Strategy Pattern
**Location**: `payment.go:5-8`

Different payment methods implement the PaymentMethod interface, allowing flexible payment processing.

```go
type PaymentMethod interface {
    ProcessPayment(amount float64) bool
    GetPaymentType() string
}
```

**Benefits**:
- Easy to add new payment methods
- Decoupled payment logic from core parking system
- Runtime payment method selection

### 4. Builder Pattern
**Location**: `parking-spot.go:17-26`

ParkingSpot uses a functional builder pattern for flexible object construction.

```go
func (ps *ParkingSpot) WithId(id string) *ParkingSpot {
    ps.id = id
    return ps
}

func (ps *ParkingSpot) WithSpotSize(spotSize SpotSize) *ParkingSpot {
    ps.spotSize = spotSize
    return ps
}
```

**Benefits**:
- Fluent interface for object construction
- Flexible and readable object creation
- Method chaining for clean code

## System Flow

### Parking a Vehicle
1. Vehicle created using Factory pattern
2. ParkingLot searches available spots across levels
3. Appropriate spot found based on vehicle size requirements
4. Ticket generated with UUID and entry time
5. Spot marked as occupied

### Exiting a Vehicle
1. Ticket validation and fee calculation
2. Payment processing using Strategy pattern
3. Spot released and marked as available
4. Ticket removed from system

## Concurrency and Thread Safety

The system implements thread-safety at multiple levels:

- **ParkingLot level**: `sync.Mutex` for ticket management and level operations
- **Level level**: `sync.Mutex` for spot allocation
- **ParkingSpot level**: `sync.Mutex` for individual spot operations

## Configuration

### Spot Distribution (per level)
- **Small spots**: 45% (for Bikes)
- **Medium spots**: 30% (for Cars)
- **Large spots**: 25% (for Trucks)

### Pricing
- **Hourly rate**: ₹50 per hour
- **Minimum charge**: 1 hour

## Running the System

```bash
# Clone the repository
git clone <repository-url>
cd Parking-Lot-LLD

# Run the application
go run .
```

### Sample Output
```
=== Parking Lot System Demo ===
ParkingLot instance created
Creation new vehicle: BIKE
Ticket <uuid> issued for vehicle B-123
...
Vehicle B-123 exited successfully
```

## File Structure

```
├── main.go           # Demo application with system usage examples
├── models.go         # Core data structures and interfaces
├── vehicles.go       # Vehicle types and Factory implementation
├── parking-lot.go    # Main ParkingLot with Singleton pattern
├── levels.go         # Level management and spot allocation
├── parking-spot.go   # Individual spot with Builder pattern
├── payment.go        # Payment processing with Strategy pattern
├── go.mod           # Go module definition
└── go.sum           # Go dependency checksums
```

## Key Learning Points

1. **Design Patterns in Practice**: Real-world application of Singleton, Factory, Strategy, and Builder patterns
2. **Concurrency Management**: Proper use of mutexes for thread-safe operations
3. **Interface Design**: Clean separation of concerns using Go interfaces
4. **Error Handling**: Graceful handling of edge cases and failures
5. **Scalable Architecture**: Modular design that can be easily extended

## Future Enhancements

- **Additional Payment Methods**: Credit Card, Cash, Digital Wallets
- **Reservation System**: Pre-booking of parking spots
- **Dynamic Pricing**: Peak hour pricing and discounts
- **Reporting System**: Usage analytics and revenue tracking
- **REST API**: Web service interface for mobile/web applications
- **Database Integration**: Persistent storage for tickets and transactions

## Dependencies

- `github.com/google/uuid`: For generating unique ticket IDs
- Go standard library: `fmt`, `time`, `sync`

---

*This implementation demonstrates clean code principles, SOLID design patterns, and concurrent programming best practices in Go.*