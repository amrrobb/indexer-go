package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("🔢 WaitGroup Explanation")
	fmt.Println("========================")

	var wg sync.WaitGroup

	fmt.Println("Starting 3 jobs...")

	// Job 1
	wg.Add(1) // Counter: 0 → 1 (tell WaitGroup "1 job starting")
	go func() {
		defer wg.Done() // Counter: 1 → 0 (tell WaitGroup "this job finished")

		fmt.Println("  Job 1: Working...")
		time.Sleep(1 * time.Second)
		fmt.Println("  Job 1: ✅ Done!")
	}()

	// Job 2
	wg.Add(1) // Counter: 1 → 2 (tell WaitGroup "1 more job starting")
	go func() {
		defer wg.Done() // Counter: 2 → 1 (tell WaitGroup "this job finished")

		fmt.Println("  Job 2: Working...")
		time.Sleep(2 * time.Second)
		fmt.Println("  Job 2: ✅ Done!")
	}()

	// Job 3
	wg.Add(1) // Counter: 2 → 3 (tell WaitGroup "1 more job starting")
	go func() {
		defer wg.Done() // Counter: 3 → 2 → 1 → 0 (tell WaitGroup "this job finished")

		fmt.Println("  Job 3: Working...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("  Job 3: ✅ Done!")
	}()

	fmt.Println("All jobs started, now waiting...")

	// Wait until counter reaches 0 (all jobs call Done())
	wg.Wait() // Blocks here until counter = 0

	fmt.Println("🎉 All jobs completed!")

	// What happens if we don't match Add(1) with Done()?
	fmt.Println("\n❌ Bad Example - Mismatched Add/Done:")
	badWaitGroupExample()
}

func badWaitGroupExample() {
	var wg sync.WaitGroup

	wg.Add(2) // Counter: 0 → 2 (expecting 2 jobs)

	go func() {
		defer wg.Done() // Counter: 2 → 1
		time.Sleep(100 * time.Millisecond)
		fmt.Println("  Only job finished")
	}()

	// Missing second goroutine! Counter stays at 1
	// wg.Wait() would block forever waiting for counter to reach 0

	// Let's fix it:
	wg.Done() // Counter: 1 → 0 (manually decrement)
	wg.Wait()

	fmt.Println("  Fixed the mismatch!")
}

/*
🔍 KEY POINTS ABOUT WaitGroup.Add(1):

1. **Counter System**:
   - Add(1) increments internal counter by 1
   - Done() decrements counter by 1
   - Wait() blocks until counter reaches 0

2. **Why Add(1) not Add(0)**:
   - You're telling WaitGroup "expect 1 job to finish"
   - Each job must call Done() exactly once

3. **Common Pattern**:
   for i := 0; i < 5; i++ {
       wg.Add(1)        // "Starting job #i"
       go func() {
           defer wg.Done()  // "Job #i finished"
           // do work
       }()
   }
   wg.Wait()  // "Wait for all 5 jobs to finish"

4. **JavaScript Equivalent**:
   const promises = []
   for (let i = 0; i < 5; i++) {
       promises.push(doAsyncWork())  // Like wg.Add(1)
   }
   await Promise.all(promises)       // Like wg.Wait()
*/