package main
import "fmt"

func main(){

	// var ptr *int

	var ptr *int
	var a int = 10
	ptr=&a
	
	fmt.Println(a)
	fmt.Println(ptr)
	fmt.Println(*ptr)
	fmt.Println(&a)

	var nilptr *int
	if nilptr==nil{
		fmt.Println("this is nil pointer")
	}
	ptrfunction(ptr)

	fmt.Println(a)


}

func ptrfunction(ptr *int){
	*ptr++
}