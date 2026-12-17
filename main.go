package main

import (
	"fmt"
	"machine"
	"time"
)

func main() {
	fmt.Println("Welcome to TinyGo!")

	led := machine.LED

	led.Configure(machine.PinConfig{
		Mode: machine.PinOutput,
	})

	fmt.Println("Everything is setup.")

	for {
		fmt.Println("Light on...")
		led.High()
		time.Sleep(time.Second)

		fmt.Println("Light off...")
		led.Low()
		time.Sleep(time.Second)
	}
}
