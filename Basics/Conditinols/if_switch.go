package main

import "fmt"

func main()  {
	fmt.Println("conditons folder")

	age:=20

	if age>18{
		fmt.Println("allowed")
	}

	score:=59
	if score>50{
		fmt.Println("pass")

	}else{
		fmt.Println("fail")
	}

	temp:=25
	if temp==25{
		fmt.Println("normal")
	}else if temp<25{
		fmt.Println("low")
	}else{
		fmt.Println("high")
	}

	fruit:="kivi"

	switch fruit{
	case "apple","pineapple":
		fmt.Println("this is apple")
	case "kivi":
		fmt.Println("this is kivi")
		fallthrough
	case "kipip":
		fmt.Println("from kivi this is executed")
	default:
		fmt.Println("unkown fruit")
	}

	marks:=82

	switch{
	case marks>90:
		fmt.Println("90%")

	case marks>80:
		fmt.Println("80%")

	default:
		fmt.Println("invalid")
	}
}