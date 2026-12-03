//semaphore.go
//Copyright (C) 2024 Dr. Joseph Kehoe
//Copyright (C) 2026 Mark Mukiiza

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Mukiiza (c00166672@setu.ie)
// Description:
// A counting semaphore built from a buffered channel.
// 20 tasks run with at most 5 at a time.
// Issues:
// None I hope
// --------------------------------------------
package main

import (
	"fmt"
	"sync"
	"time"
)

// make struct containing channel
// add init, acquire and release
type Semaphore struct {
	theCounter chan struct{}
}

// InitSemaphore creates a semaphore that at most n routines can hold at once
func InitSemaphore(n int) *Semaphore {
	return &Semaphore{make(chan struct{}, n)} //buffer size n = max routines allowed in at once
}

// Acquire takes a slot, blocking if all of them are taken
func Acquire(sem *Semaphore) {
	sem.theCounter <- struct{}{} //take a slot, blocks when all n are taken
}

// Release frees a slot so a waiting routine can continue
func Release(sem *Semaphore) {
	<-sem.theCounter //free a slot so a waiting routine can continue
}

// main starts 20 tasks but the semaphore only lets 5 run at once
func main() {
	//maxGoroutines := 5
	//semaphore := make(chan struct{}, maxGoroutines)

	semaphore := InitSemaphore(5)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		// each task waits for a free slot, runs, then gives the slot back
		go func(i int) {
			defer wg.Done()
			//semaphore <- struct{}{}
			//defer func() { <-semaphore }()
			Acquire(semaphore) //blocks while 5 tasks are running
			defer Release(semaphore)

			// Simulate a task
			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}
