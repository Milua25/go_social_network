package main

import (
	"fmt"
	"time"
)

type StatefulWorker struct {
	count int
	ch    chan int
}

func (w *StatefulWorker) Start() {
	go func() {
		for {
			select {
			case value := <-w.ch:
				w.count += value
				fmt.Printf("Worker count: %d\n", w.count)
			}
		}
	}()
}

func (w *StatefulWorker) Send(v int) {
	w.ch <- v
}

func main() {
	stWorker := &StatefulWorker{
		ch: make(chan int),
	}
	stWorker.Start()

	for i := range 10 {
		stWorker.Send(i)
		time.Sleep(1 * time.Second)
	}
}
