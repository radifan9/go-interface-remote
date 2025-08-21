// Package remote demonstrates Go interfaces through a universal remote control system
package remote

import "fmt"

// TV represents a televesion electronic device
// This struct holds the state and properties of a TV
type TV struct {
	Brand      string
	IsScreenOn bool
}

// Method On() turn on the TV
// Uses a pointer receiver (*TV) so it can modify the original struct instance
// Without pointer receiver, we would only modify a copy of the struct
func (t *TV) On() {
	t.IsScreenOn = true
	condition := flag(t.IsScreenOn)
	fmt.Printf("TV %s is turned %s\n", t.Brand, condition)
}

// Method Off() turns off the TV
func (t *TV) Off() {
	t.IsScreenOn = false
	condition := flag(t.IsScreenOn)
	fmt.Printf("TV %s is turned %s\n", t.Brand, condition)
}

// Electronic defines the interface that all controllable electronic devices must implement
// An interface in Go is a contract - any type that has these methods AUTOMATICALLY satisfies this interface
// This is called "implicit interface satisfaction" - no explicit declaration needed
type Electronic interface {
	On()
	Off()
}

// UniversalRemote can control any device that implements the Electronic interface
// This demonstrates polymorphism - one function can work with different types
// As long as they implement the required interface methods
func UniversalRemote(instruction string, electronic Electronic) {
	switch instruction {
	case "ON":
		// Turn ON
		electronic.On()
	case "OFF":
		// Torn OFF
		electronic.Off()
	default:
		return
	}
}

// Flag function
func flag(condition bool) string {
	if condition == true {
		return "ON"
	}
	return "OFF"
}
