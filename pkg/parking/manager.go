package parking

import (
	"errors"
	"fmt"
)

func (m *Manager) CreateParkingLot(capacity int) error {
	if capacity <= 0 {
		return errors.New("invalid capacity: must be greater than 0")
	}

	slots := make([]*Slot, capacity)

	for i := 0; i < capacity; i++ {
		slots[i] = &Slot{
			Number: i + 1, 
			Car:    nil,
		}
	}

	m.Capacity = capacity
	m.Slots = slots

	fmt.Printf("Created parking lot with %d slots\n", capacity)
	return nil
}

func (m *Manager) Park(registration string) error {
	if len(m.Slots) == 0 {
		return errors.New("parking lot not created yet")
	}

	for _, slot := range m.Slots {
		if slot.Car == nil {
			slot.Car = &Car{Registration: registration}
			fmt.Printf("Allocated slot number: %d\n", slot.Number)
			return nil
		}
	}

	fmt.Println("Sorry, parking lot is full")
	return nil
}

func (m *Manager) Leave(registration string, hours int) error {
	if len(m.Slots) == 0 {
		return errors.New("parking lot not created yet")
	}

	for _, slot := range m.Slots {
		if slot.Car != nil && slot.Car.Registration == registration {
			charge := calculateCharge(hours)
			fmt.Printf(
				"Registration number %s with Slot Number %d is free with Charge $%d\n",
				registration, slot.Number, charge,
			)
			slot.Car = nil 
			return nil
		}
	}

	fmt.Printf("Registration number %s not found\n", registration)
	return nil
}

func calculateCharge(hours int) int {
	if hours <= 2 {
		return 10
	}
	return 10 + (hours-2)*10
}

func (m *Manager) Status() error {
	if len(m.Slots) == 0 {
		return errors.New("parking lot not created yet")
	}

	fmt.Println("Slot No.\tRegistration No.")
	empty := true

	for _, slot := range m.Slots {
		if slot.Car != nil {
			fmt.Printf("%d\t\t%s\n", slot.Number, slot.Car.Registration)
			empty = false
		}
	}

	if empty {
		fmt.Println("Parking lot is empty")
	}

	return nil
}
