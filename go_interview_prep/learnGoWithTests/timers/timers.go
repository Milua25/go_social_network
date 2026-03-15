package main

import (
	"fmt"
	"time"
)

func main() {

	// Scheduling delayed operations
	timer := time.NewTimer(2 * time.Second)

	go func() {
		<-timer.C
		fmt.Println("Delayed operation executed")
	}()

	fmt.Println("Waiting for delayed operation to execute")

	// timeout := time.After(5 * time.Second)
	// done := make(chan bool)

	// go func() {
	// 	longRunningOperation()
	// 	done <- true
	// }()

	// select {
	// case <-timeout:
	// 	fmt.Println("Operation timed out")
	// case <-done:
	// 	fmt.Println("Operation completed")
	// }

	// time.AfterFunc(2*time.Second, func() {
	// 	fmt.Println("Timer expired")
	// })

	// fmt.Println("Timer started")
	// timer := time.NewTimer(2 * time.Second)
	// fmt.Println("Timer channel:", timer.C)
	// stopped := timer.Stop()
	// fmt.Println("Timer stopped:", stopped)
	// timer.Reset(1 * time.Second)

	// <-timer.C
	// fmt.Println("Timer expired")

}

func longRunningOperation() {
	for i := range 10 {
		fmt.Println("Working...", i)
		time.Sleep(100 * time.Millisecond)
	}
}
