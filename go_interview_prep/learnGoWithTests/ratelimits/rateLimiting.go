package main

import (
	"fmt"
	"sync"
	"time"
)

// type RateLimiter struct {
// 	tokens     chan struct{}
// 	refillTime time.Duration
// }

// func NewRateLimiter(rateLimit int, refillTime time.Duration) *RateLimiter {
// 	rL := &RateLimiter{
// 		tokens:     make(chan struct{}, rateLimit), // buffered channel to store the tokens
// 		refillTime: refillTime,
// 	}
// 	for range rateLimit {
// 		rL.tokens <- struct{}{}
// 	}
// 	go rL.startRefill()
// 	return rL
// }

// // refill the tokens
// func (rl *RateLimiter) startRefill() {
// 	ticker := time.NewTicker(rl.refillTime)
// 	defer ticker.Stop()

// 	for {
// 		select {
// 		case <-ticker.C:
// 			select {
// 			case rl.tokens <- struct{}{}:
// 				fmt.Println("Token refilled")
// 			default:
// 				fmt.Println("Token channel is full")
// 			}
// 		}
// 	}
// }

// func (rl *RateLimiter) allow() bool {
// 	select {
// 	case <-rl.tokens:
// 		fmt.Println("Token allowed")
// 		return true
// 	default:
// 		fmt.Println("Token not available")
// 		return false
// 	}
// }

// Window counter
// type RateLimiter struct {
// 	mu         sync.Mutex
// 	counter    int
// 	limit      int
// 	windowSize time.Duration
// 	resetTime  time.Time
// }

// func NewRateLimiter(rateLimit int, windowSize time.Duration) *RateLimiter {
// 	return &RateLimiter{
// 		limit:      rateLimit,
// 		windowSize: windowSize,
// 	}
// }

// func (rl *RateLimiter) allow() bool {
// 	rl.mu.Lock()
// 	defer rl.mu.Unlock()

// 	if time.Now().After(rl.resetTime) {
// 		rl.counter = 0
// 		rl.resetTime = time.Now().Add(rl.windowSize)
// 	}

// 	if rl.counter < rl.limit {
// 		rl.counter++
// 		return true
// 	}
// 	return false

// }

type LeakyBucket struct {
	capacity int
	leakRate time.Duration
	tokens   int
	lastLeak time.Time
	mu       sync.Mutex
}

func NewLeakyBucket(capacity int, leakRate time.Duration) *LeakyBucket {
	return &LeakyBucket{
		capacity: capacity,
		leakRate: leakRate,
		tokens:   capacity,
		lastLeak: time.Now(),
		mu:       sync.Mutex{},
	}
}
func (lb *LeakyBucket) allow() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(lb.lastLeak)
	tokenToAdd := int(elapsed / lb.leakRate)
	lb.tokens = lb.tokens + tokenToAdd

	if lb.tokens > lb.capacity {
		lb.tokens = lb.capacity
	}
	lb.lastLeak = lb.lastLeak.Add(time.Duration(tokenToAdd) * lb.leakRate)

	if lb.tokens > 0 {
		lb.tokens--
		return true
	}
	return false
}

func main() {
	lb := NewLeakyBucket(5, 1*time.Second)
	for range 10 {
		if lb.allow() {
			fmt.Println("Request allowed")
		} else {
			fmt.Println("Request denied")
		}

		// fmt.Println("Rate Limiting")
		// // initialize the rate limiter
		// rl := NewRateLimiter(5, 1*time.Second)

		// for i := 0; i < 10; i++ {
		// 	time.Sleep(10000 * time.Millisecond)
		// 	if rl.allow() {
		// 		fmt.Println("Request allowed")
		// 	} else {
		// 		fmt.Println("Request denied")
		// 	}
		// }

		// ===== WINDOW COUNTER ===== (time based)
		// rl := NewRateLimiter(5, 1*time.Second)
		// for i := 0; i < 10; i++ {
		// 	time.Sleep(100 * time.Millisecond)
		// 	if rl.allow() {
		// 		fmt.Println("Request allowed")
		// 	} else {
		// 		fmt.Println("Request denied")
		// 	}
	}

}
