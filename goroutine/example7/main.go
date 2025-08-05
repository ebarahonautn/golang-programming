package main

import (
    "fmt"
    "sync"
    "time"
	"sync/atomic"
)

// Example 1: Race Condition Problem
func raceConditionExample() {
    fmt.Println("=== Race Condition Example ===")
    counter := 0
    var wg sync.WaitGroup

    // Start 1000 goroutines that increment counter
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter++ // RACE CONDITION: Multiple goroutines modifying same variable
        }()
    }

    wg.Wait()
    fmt.Printf("Expected: 1000, Actual: %d\n", counter) // Often less than 1000!
}

// Example 2: Fixed with Mutex
func mutexSolution() {
    fmt.Println("\n=== Mutex Solution ===")
    counter := 0
    var mu sync.Mutex
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            mu.Lock()   // Lock before accessing shared data
            counter++   // Now safe to modify
            mu.Unlock() // Unlock after modification
        }()
    }

    wg.Wait()
    fmt.Printf("Expected: 1000, Actual: %d\n", counter) // Always 1000!
}

// Example 3: Fixed with Atomic Operations
func atomicSolution() {
    fmt.Println("\n=== Atomic Solution ===")
    var counter int64
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            // Atomic increment - thread-safe without mutex
            atomic.AddInt64(&counter, 1)
        }()
    }

    wg.Wait()
    fmt.Printf("Expected: 1000, Actual: %d\n", counter) // Always 1000!
}

// Example 4: Fixed with Channels
func channelSolution() {
    fmt.Println("\n=== Channel Solution ===")
    counter := 0
    incrementChan := make(chan int, 1000)
    var wg sync.WaitGroup

    // Producer goroutines
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            incrementChan <- 1 // Send increment signal
        }()
    }

    // Consumer goroutine
    go func() {
        for increment := range incrementChan {
            counter += increment
        }
    }()

    wg.Wait()
    close(incrementChan)
    time.Sleep(10 * time.Millisecond) // Give consumer time to finish

    fmt.Printf("Expected: 1000, Actual: %d\n", counter)
}

// Example 5: Detecting Race Conditions
func detectRaceCondition() {
    fmt.Println("\n=== Race Detection Example ===")
    fmt.Println("Run with: go run -race main.go")
    fmt.Println("Or build with: go build -race")
    
    data := make(map[string]int)
    var wg sync.WaitGroup

    // Multiple goroutines writing to same map
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            key := fmt.Sprintf("key%d", id%3) // Same keys used by multiple goroutines
            data[key] = id                    // RACE CONDITION on map access
        }(i)
    }

    wg.Wait()
    fmt.Printf("Final map: %v\n", data)
}

func main() {
    // Run race condition example multiple times to see inconsistent results
    for i := 0; i < 3; i++ {
        raceConditionExample()
    }

    // Show solutions
    mutexSolution()
    atomicSolution()
    channelSolution()
    detectRaceCondition()

    fmt.Println("\n=== Race Condition Summary ===")
    fmt.Println("Problem: Multiple goroutines accessing shared data without synchronization")
    fmt.Println("Solutions:")
    fmt.Println("1. Mutex/RWMutex - Locks for exclusive access")
    fmt.Println("2. Atomic operations - Lock-free operations")
    fmt.Println("3. Channels - Communication instead of shared memory")
    fmt.Println("4. sync.Once - Ensure code runs only once")
    fmt.Println("\nDetection: Use 'go run -race' to detect race conditions")
}