package main

import (
	"time"
	"fmt"
)



func measure(name string) func() {
	start := time.Now()

	return func() {
		fmt.Printf("%s took %v\n", name, time.Since(start))
	}
}


func slowWork() {
	defer measure("slowWork")() // го будет вызывать функции сразу, пока не останется последней, что бы отдать ее деферу.
	time.Sleep(50 * time.Millisecond) // то есть сначала засекается время, потом таймслип, потом принт.
}

