package main

import "fmt"

func main(){
	a,b:=10,15
	result :=0

	result = a + b
	fmt.Println("Addition is :",result)
	result = a - b	
	fmt.Println("Subtraction is :",result)
	result = a * b
	fmt.Println("Multiplication is :",result)
	result = a / b
	fmt.Println("Division is :",result)
	result = a % b
	fmt.Println("Modulus is :",result)

	const p float64 = 22/7
	fmt.Println("Value of pi is :",p)

	const q float64 = 22.0/7.0
	fmt.Println("Value of pi is :",q)
}