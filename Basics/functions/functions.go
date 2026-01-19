package main

import "fmt"

func functions(){

	// func namevariable(parameter valuetype) return type {  ......  return value}
	fmt.Println(add(2,3))

	//anonymus function 
	greet := func(){
		fmt.Println("hello user from anonymus function")
	}

	multiply := func (a,b int) int {
		return a*b
	}


	greet()

	a:=multiply(3,5)
	fmt.Println(a)

	//declare func to other variables and use it
	sum := add
	fmt.Println(sum(2,4))

	//passing function as aurgument
	fmt.Println(applyOperation(10,4,add))


	// Returning and using a function
	multiplyBy2 := createMultiplier(2)
	fmt.Println("6 * 2 = ", multiplyBy2(6))

}

func add(a ,b int) int{
	return a+b
}

// Function that takes a function as an argument
func applyOperation(x int, y int, sum func(int, int) int) int {
	return sum(x, y)
}

// Function that returns a function
func createMultiplier(factor int) func(int) int {

	return func(x int) int {
		
		return x * factor
	}

}