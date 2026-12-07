// MIT License (MIT)

// Command gamepad creates a virtual Xbox 360 style gamepad that toggles
// the A button every second until enter is pressed.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/ynsta/uinput"
)

func main() {
	pad, err := uinput.NewGamepad("Microsoft X-Box 360 pad")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := pad.Close(); err != nil {
			log.Print(err)
		}
	}()

	if path, err := pad.EventPath(); err == nil {
		fmt.Println("created", path)
	}

	quit := make(chan struct{})
	done := make(chan struct{})

	go func() {
		defer close(done)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		toggle := uinput.EventValue(1)
		for {
			select {
			case <-quit:
				return
			case <-ticker.C:
				if err := pad.KeyEvent(uinput.BTN_A, toggle); err != nil {
					log.Print(err)
				}
				if err := pad.SynEvent(); err != nil {
					log.Print(err)
				}
				toggle = 1 - toggle
			}
		}
	}()

	fmt.Println("Press enter to exit")
	_, _ = fmt.Scanln()
	close(quit)
	<-done
}
