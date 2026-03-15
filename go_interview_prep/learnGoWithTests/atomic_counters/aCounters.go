package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type atomicCounter struct {
	counter int64
}

func (c *atomicCounter) Increment() {
	atomic.AddInt64(&c.counter, 1) // add 1 to the counter
}

func (c *atomicCounter) Value() int64 {
	return atomic.LoadInt64(&c.counter) // get the value of the counter
}

func main() {
	var wg sync.WaitGroup
	counter := &atomicCounter{}

	numWorkers := 10
	for range numWorkers {
		wg.Add(1)
		wg.Go(func() {
			defer wg.Done()
			for range 1000 {
				counter.Increment()
			}
		})
	}

	wg.Wait()
	fmt.Println("All workers finished")
	fmt.Println("Counter value:", counter.Value())
}
