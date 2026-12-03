//signalling.go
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
// Two goroutines signal each other through an unbuffered channel,
// so both finish Part A before either starts Part B.
// Issues:
// None I hope
// --------------------------------------------
package main

import (
	"fmt"
	"sync"
	"time"
)

//Global variables shared between functions --A BAD IDEA

// main starts two routines that wait for each other at an unbuffered channel,
// so both finish Part A before either starts Part B
func main() {
	var wg sync.WaitGroup
	barrier := make(chan bool)

	// doStuffOne does Part A, signals StuffTwo, then does Part B
	doStuffOne := func() bool {
		fmt.Println("StuffOne - Part A")
		//wait here
		barrier <- true //blocks until StuffTwo receives
		fmt.Println("StuffOne - PartB")
		wg.Done()
		return true
	}
	// doStuffTwo does Part A, waits for StuffOne's signal, then does Part B
	doStuffTwo := func() bool {
		time.Sleep(time.Second * 5)
		fmt.Println("StuffTwo - Part A")
		//wait here

		<-barrier //blocks until StuffOne sends
		fmt.Println("StuffTwo - PartB")
		wg.Done()
		return true
	}
	wg.Add(2)
	go doStuffOne()
	go doStuffTwo()
	wg.Wait() //wait here until everyone (2 go routines) is done

}
