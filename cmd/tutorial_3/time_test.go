package main

import {
	"fmt"
	"time"
}

func main(){

	var n int = 100000
	var testslide = []int{}
	var testslide = make([]int,0,n)

	fmt.Printf("Total time without preallocation: %v\n", timeLoop(testslide, n))
	fmt.Printf("Total time with preallocation: %v", timeLoop(testSlice2,n))

}

func timeLoop(Slice []int, n int) time.Duration{
	var t0 = time.Now()
	for len(slice)< n {
		slice = append(slice,1)
	}

	return time.Since(t0)

