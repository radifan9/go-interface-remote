package main

import (
	"fmt"

	"github.com/radifan9/go-interface-remote/internal/remote"
)

func main() {
	fmt.Println("This project aim to give understanding to Go Interface.")

	// Make an instance of TV called samsung
	samsung := remote.TV{Brand: "Samsung"}

	// Using the interface
	remote.UniversalRemote("ON", &samsung)
	remote.UniversalRemote("OFF", &samsung)
}
