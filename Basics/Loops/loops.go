package main

import "fmt"

func main() {
	mul := 14

	for i := 0; i <= 5; i++ {
		fmt.Println(i)
	}

	for i := 10; i >= 0; i-- {
		fmt.Println(i)
	}

	for i := 0; i <= 10; i++ {
		fmt.Println(i * mul)
	}

	//itreate over slices
	numbers:=[]int {1,22,46,89,9,7}

	for index,values:=range numbers{
		fmt.Printf("index : %v , vales: %v\n", index,values)
	}

	// Nested loops
	rows:=5

	//outer Loop
	for i:=0;i<rows;i++{
		//inner loop
		for j:=0;j<=i;j++{
			fmt.Printf("*")
		}
		fmt.Println()
	}


	// itreative using range over int , similar like python

	for i:= range 10{
		fmt.Println(i)
	}

	//while loops
	i:=0
	for i<10{
		fmt.Println(i)
		i++
	}

	//countinue statment
	num:=1
	for num<=10{
		if num%2==0{
			num++
			continue
		}
		fmt.Println("odd number :",num)
		num++

	}
}
