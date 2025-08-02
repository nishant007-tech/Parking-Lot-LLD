package main

import "fmt"

type PaymentMethod interface {
	ProcessPayment(amount float64) bool
	GetPaymentType() string
}

type UPIPayment struct {
	UpiID string
	Pin   string
}

func NewUPIPayment(upiID, pin string) *UPIPayment {
	return &UPIPayment{
		UpiID: upiID,
		Pin:   pin,
	}
}

func (upi *UPIPayment) ProcessPayment(amount float64) bool {
	fmt.Println()
	fmt.Printf("Processing UPI payment of $%.2f...\n", amount)
	if upi.UpiID == "upi@fail" {
		return false
	}
	return true
}

func (u *UPIPayment) GetPaymentType() string {
	return "UPI"
}

type PaymentProcessor struct{}

func NewPaymentProcessor() PaymentProcessor {
	return PaymentProcessor{}
}

func (pp *PaymentProcessor) ProcessPayment(ticket *Ticket, paymentMethod PaymentMethod, amount float64) bool {
	return paymentMethod.ProcessPayment(amount)
}
