package main

import (
	"fmt"
	"time"
)

func main() {
	ch1 := make(chan string)
	var ch2 chan string // ch2 is a nil channel


	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "message from ch1"
	}()

	select {
	case msg := <-ch1:
		fmt.Println(msg)
	case msg := <-ch2: // This case will never be selected as ch2 is nil and blocks
		fmt.Println(msg)
	case <-time.After(2 * time.Second):
		fmt.Println("Timeout occurred")
	}
}