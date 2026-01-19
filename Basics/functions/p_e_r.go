package main

import "fmt"

func main() {

	// panic(interface{})

	// Example of a valid input
	process(10)

	// Example of an invalid input
	process(-3)

	pro()
	fmt.Println("Returned from process")
}

func process(input int) {

	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2")

	if input < 0 {
		fmt.Println("Before Panic")
		panic("input must be a non-negative number")
		// fmt.Println("After Panic")
		// defer fmt.Println("Deferred 3")
	}
	fmt.Println("Processing input:", input)


}


func pro() {
	defer func() {
		// if r := recover(); r != nil {
		r := recover()
		if r != nil {
			fmt.Println("Recovered:", r)
		}
	}()

	fmt.Println("Start Process")
	panic("Something went wrong!")
	fmt.Println("End Process")
}