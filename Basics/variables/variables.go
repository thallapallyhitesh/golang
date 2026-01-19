package main

import "fmt"

var globalname string = "balam balam" // this is global variable & it is only declared using var . cant be declared using :=

func main(){
	

	// 1st way to intialize variable
	var name string = "hitesh"
	var age int = 21
	var balance = 10
	quote := "bankai minazuki"
	fmt.Print(name,age,balance,quote)

	//default values 
	// 0 , false , "" , nil 


	//constants
	const pi = 3.14
	fmt.Print(pi)

	// assign multiple values
	const(
		monday=1
		tuesday=2
		wednesday=3
		thursday=4
		friday=5
		saturday int=6
		sunday int=7
	)

}
