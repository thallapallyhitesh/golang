package main

import "fmt"

func arrays(){
	fmt.Println("Arrays in Go")
	// var arrayname [size]elementype

	var number [10]int
	fmt.Println(number)

	number[4]=22
	fmt.Println(number)

	number[0]=9
	fmt.Println(number)



	fruits :=[5]string{"apple","banana","grapes"}
	fmt.Println(fruits)
	fmt.Println("third fruit",fruits[2])

	originalArray := [3]int{1, 2, 3}
	copiedArray := originalArray

	copiedArray[0] = 100

	fmt.Println("Original array:", originalArray)
	fmt.Println("Copied array:", copiedArray)


	//looping through array
	for i:=0;i<len(number);i++{
		fmt.Println(number[i])
	}

	//best method to itreate over array
	for index , value := range number{
		fmt.Printf("index : %v , value : %v\n",index,value)

	}

	// we can use underscore to discard the value if we dont want to use
	for _, value := range number{
		fmt.Printf("index :  , value : %v\n",value)
	}

	//multidimensional array
	var matrix [3][3]int=[3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println(matrix)

	//chaing array value at address
	original := [3]int{1, 2, 3}
	var copied *[3]int

	copied = &original
	copied[0] = 100

	fmt.Println("Original array:", original)
	
}