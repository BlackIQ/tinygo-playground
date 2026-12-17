# TinyGo Playground

Learning and working with **TinyGo** with some Raspberry Pies.

## Playground

Here is a very fast documentation about TinyGo.

## TinyGo Command

Here are usefull commands you need to know.

1. How to flash?

Flash means clear the board and copy new program.

```shell
tinygo flash -target=<the target>
```

The target can be pico, pico2-w or anything. Based on your own device.

> Target is the model of your device. Checkout [here to see all suported devices](https://tinygo.org/docs/reference/microcontrollers).

2. Monitor the serial

```shell
tinygo flash -target=<the target> -monitor
```

I'll talk about monitor later. Down below.

### Machine

Everything handles by `machine` package. You have to import it:

```go
package main

import (
	"machine"
)

func main() {

}
```

### RPI Onboard LED

The onboard RPI LED is `machine.LED`. We also have this on **MicroPython** too.

```go
package main

import (
	"machine"
)

func main() {
	led := machine.LED
}
```

### Pin mode

We have a lot of pin modes. For example:

Digital pins:

- PinOutput
- PinInput
- PinInputPullup
- PinInputPulldown

Analog pins:

- PinAnalog

### How to set the pin mode?

Consider the onboard led.

```go
package main

import (
	"machine"
)

func main() {
	led := machine.LED

	led.Configure(machine.PinConfig{
		Mode: machine.PinOutput,
	})
}
```

We use `machine.PinConfig` and set the `Mode` to the mode we want. Now the LED is pin out.

### What about other pins? Like GPIO 0 and GPIO 1!?

Well, it's too easy!

```go
package main

import (
	"machine"
)

func main() {
	redLED := machine.GPIO20

	redLED.Configure(machine.PinConfig{
		Mode: machine.PinOutput,
	})
}
```

As you already know how to configure the pin, now we defined a pin at GPIO 20!

### How to change the status?

If you want to make the LED on and off you should use `High()` and `Low()`.

Example of a blinking red LED at GPIO 20:

```go
package main

import (
	"machine"
	"time"
)

func main() {
	redLED := machine.GPIO20

	redLED.Configure(machine.PinConfig{
		Mode: machine.PinOutput,
	})

	for {
		redLED.High()
		time.Sleep(time.Second)

		redLED.Low()
		time.Sleep(time.Second)
	}
}
```

See!? Now we have a loop that turn the red LED on and after 1 second turn it off. Then again and again.

### Serial Monitor

Sometimes you want to debug, print or log something. How to watch the output? Just run `tinygo monitor` at your terminal.

![TinyGo Monitoring](media/tinygo-monitor.png)

To log things use `println()` only. Example:

```go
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
```

## How to setup and run?

Here is how you can setup and run:

### Setup

1. Install **Go** compiler.
2. Install **TinyGo** on your device. For example with `brew`.

### Run

1. Clone the repo
2. Go inside the directory
3. Flash the device:

```shell
tinygo flash -target=<target> ./main.go
```

> Target is the model of your device. Checkout [here to see all suported devices](https://tinygo.org/docs/reference/microcontrollers).
