package main

import (
	"fmt"
	"sync"
	"time"
)

type Worker struct {
	ID     int
	Task   string
	Result int
}

// basic worker function
func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

// example of using wait groups with channels
func workerWithChannels(id int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	results <- id * 2
	fmt.Printf("Worker %d done\n", id)
}

// performTask
func (w *Worker) performTask(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d performing task: %s\n", w.ID, w.Task)
	time.Sleep(2 * time.Second)
	w.Result = w.ID * 2
	fmt.Printf("Worker %d performed task: %s\n", w.ID, w.Task)
}

func main() {

	var wg sync.WaitGroup
	// numWorkers := 3
	// wg.Add(numWorkers)
	// for i := 1; i <= numWorkers; i++ {
	// 	go worker(i, &wg)
	// }

	// results := make(chan int, numWorkers)

	// for i := 1; i <= numWorkers; i++ {
	// 	go workerWithChannels(i, results, &wg)
	// 	// go worker(i, &wg)
	// }
	// go func() {
	// 	wg.Wait()
	// 	defer close(results)
	// }()

	// for i := 1; i <= numWorkers; i++ {
	// 	result := <-results
	// 	fmt.Printf("Result %d: %d\n", i, result)
	// }
	// fmt.Println("All workers finished")

	// ==== USING WORKERS ====
	workers := []*Worker{
		{ID: 1, Task: "Task 1"},
		{ID: 2, Task: "Task 2"},
		{ID: 3, Task: "Task 3"},
		{ID: 4, Task: "Task 4"},
		{ID: 5, Task: "Task 5"},
		{ID: 6, Task: "Task 6"},
		{ID: 7, Task: "Task 7"},
		{ID: 8, Task: "Task 8"},
		{ID: 9, Task: "Task 9"},
		{ID: 10, Task: "Task 10"},
	}

	// wg.Add(len(workers))
	for _, worker := range workers {
		wg.Add(1)
		go worker.performTask(&wg)
	}
	wg.Wait() // block until all workers are finished

	for _, worker := range workers {
		fmt.Printf("Worker %d result: %d\n", worker.ID, worker.Result)
	}
	fmt.Println("All workers finished")
}
