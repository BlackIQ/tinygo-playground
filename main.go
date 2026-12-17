package main

import (
	"machine"
	"time"
)

func main() {
	println("Welcome to the TinyGo!")

	onboard := machine.LED

	onboard.Configure(machine.PinConfig{
		Mode: machine.PinOutput,
	})

	for {
		println("Turning the LED on...")
		onboard.High()
		time.Sleep(time.Second / 2)

		println("Turning the LED off...")
		onboard.Low()
		time.Sleep(time.Second / 2)
	}
}
