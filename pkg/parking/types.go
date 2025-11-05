package parking

type Car struct {
	Registration string
}

type Slot struct {
	Number int
	Car    *Car
}

type Manager struct {
	Capacity int
	Slots    []*Slot
}
