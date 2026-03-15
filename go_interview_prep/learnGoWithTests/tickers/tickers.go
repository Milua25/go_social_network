package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(time.Second)
	stop := time.After(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case stopTime := <-stop:
			fmt.Println("Ticker timed out at", stopTime)
			return
		case tick := <-ticker.C:
			fmt.Println("Ticker ticked at", tick)
			periodTask()
		}
	}
	// i := 0
	// for tick := range ticker.C {
	// 	fmt.Println("Ticker ticked at", tick)
	// 	i++
	// 	if i == 5 {
	// 		ticker.Stop()
	// 		//return
	// 	}
	// }

	// done := make(chan bool)
	// i := 0
	// go func(x int) {
	// 	for tick := range ticker.C {
	// 		fmt.Println("Ticker ticked at", tick)
	// 		x++
	// 		if x == 5 {
	// 			done <- true
	// 			ticker.Stop()
	// 		}
	// 	}
	// }(i)
	// select {
	// case <-done:
	// 	fmt.Println("Ticker stopped")
	// case <-time.After(10 * time.Second):
	// 	fmt.Println("Ticker timed out")
	// }
	// time.Sleep(5 * time.Second)
	// ticker.Stop()
	//fmt.Println("Ticker stopped")

}

func periodTask() {
	fmt.Println("Period task performing...", time.Now())
}
