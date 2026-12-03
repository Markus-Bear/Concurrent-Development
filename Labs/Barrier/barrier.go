//barrier.go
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

//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Mukiiza (c00166672@setu.ie)
// Description:
// A simple barrier for 10 goroutines using a Mutex and a Semaphore.
// Every goroutine finishes Part A before any starts Part B.
// Issues:
// Single use: it can't be reused in a loop (see Lab Four)
//--------------------------------------------

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

// Place a barrier in this function --use Mutex's and Semaphores
// doStuff does Part A, waits at the barrier until all routines have done Part A,
// then does Part B. The last routine to arrive opens the semaphore and each
// routine that gets through lets the next one through
func doStuff(goNum int, arrived *int, max int, wg *sync.WaitGroup, theLock *sync.Mutex, sem *semaphore.Weighted, ctx context.Context) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A
	theLock.Lock()
	*arrived++
	if *arrived == max { //last to arrive opens the lock
		sem.Release(1)
	}
	theLock.Unlock()
	sem.Acquire(ctx, 1) //lock: wait here until it is opened
	sem.Release(1)      //then let the next goroutine through
	fmt.Println("PartB", goNum)
	wg.Done()
	return true
}

// main takes every permit so the semaphore starts locked, starts the routines
// and waits for them all to finish
func main() {
	totalRoutines := 10
	arrived := 0
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	ctx := context.TODO()
	var theLock sync.Mutex
	sem := semaphore.NewWeighted(int64(totalRoutines))
	sem.Acquire(ctx, int64(totalRoutines)) //take every permit so the lock starts locked (value 0)
	for i := range totalRoutines {         //create the go Routines here
		go doStuff(i, &arrived, totalRoutines, &wg, &theLock, sem, ctx)
	}
	wg.Wait() //wait for everyone to finish before exiting
}
