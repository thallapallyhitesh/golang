package main

import (
	"fmt"  
	"slices"
)

func slices_own(){
 
	// var numbers []int
	// var numbers1 =[]int{1,2,3,4,5}
	
	// numbers3 := []int{4,5,6,7}

	// // slice using make with capacity
	// slice_make := make([]int,5)

	//slice from array
	a:= [5]int{1,2,3,4,5}
	a1:=a[1:4]

	fmt.Println(a1)

	//append at end
	a1=append(a1, 10,20)
	fmt.Println(a1)

	slicecopy :=make([]int,len(a1))
	copy(slicecopy,a1)
	fmt.Println(slicecopy)

	//nil - slice - does not refrence any array
	var nilslice []int
	println(nilslice)

	//itreate slice
	for ind,val:=range a1{
		fmt.Println("index",ind,"value",val)
	}

	fmt.Println("Element at index 3 of slice1", a1[3])

	if slices.Equal(a1,slicecopy){
		fmt.Println("yeah!!!")
	}

	//multi d slice using loops
	two2d:=make([][]int,3)
	
	for i:=0;i<3;i++{
		in_length:=i+1
		two2d[i]=make([]int,in_length)
		for j:=0;j<in_length;j++{
			two2d[i][j]=i+j
		}
	}


	fmt.Println(two2d)

}

