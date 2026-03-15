package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	my    sync.Mutex
	value int
}

// increment the counter
func (c *Counter) Increment() {
	c.my.Lock()
	defer c.my.Unlock()
	c.value++
}

// get the value of the counter
func (c *Counter) getValue() int {
	c.my.Lock()
	defer c.my.Unlock()
	return c.value
}

func main() {

	counter := &Counter{}
	workers := 10
	// lock the resource
	wg := sync.WaitGroup{}
	for range workers {
		wg.Go(func() {
			for range 1000 {
				counter.Increment()
			}
		})
	}

	fmt.Println("Waiting for all goroutines to finish")
	wg.Wait()
	fmt.Println("Counter value:", counter.getValue())
	fmt.Println("All goroutines finished")

}
