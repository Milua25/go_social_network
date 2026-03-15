package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	fmt.Println("Starting program...")
	pid := os.Getpid()
	fmt.Println("Program PID:", pid)

	signals := make(chan os.Signal, 1)

	// notify the channel on interrupt signal or kill signal
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR1, syscall.SIGUSR2)

	go func() {
		// for sig := range signals {
		// 	switch sig {
		// 	case syscall.SIGINT:
		// 		fmt.Println("Received interrupt signal:", sig)
		// 	case syscall.SIGTERM:
		// 		fmt.Println("Received terminate signal:", sig)
		// 	case syscall.SIGUSR1:
		// 		fmt.Println("Received signal 1:", sig)
		// 		continue
		// 	case syscall.SIGUSR2:
		// 		fmt.Println("Received signal 2:", sig)
		// 		continue
		// 	}
		// 	fmt.Println("Exiting...")
		// 	os.Exit(0)

		for {
			select {
			case sig := <-signals:
				switch sig {
				case syscall.SIGINT:
					fmt.Println("Received interrupt signal:", sig)
				case syscall.SIGTERM:
					fmt.Println("Received terminate signal:", sig)
				case syscall.SIGUSR1:
					fmt.Println("Received signal 1:", sig)
					continue
				case syscall.SIGUSR2:
					fmt.Println("Received signal 2:", sig)
					continue
				}
				fmt.Println("Exiting...")
				os.Exit(0)
			default:
				fmt.Println("Waiting for signal...")
				time.Sleep(1 * time.Second)
			}
		}
	}()

	for {
		fmt.Println("Job in progress...")
		time.Sleep(5 * time.Second)
	}

}
