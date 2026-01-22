package main

import (
	"fmt"
	
)


// declaring the strcuts 
	type Person struct {
		firstname string
		lastname  string
		age       int
		location Address // embeded struct
	}

	func (p1 Person) fullname() string{
	return p1.firstname + " " + p1.lastname
	}

	type Address struct{
		country string
		state string
		city string
	}

func main() {

	

	//intializeing the strcut with the values
	p1 := Person{
		firstname: "jhon",
		lastname:  "doe",
		location: Address{
			country: "india",
			state: "telengana",
			city: "hyd",
		},
	}

	p1.age=31

	//accessing the struct values
	fmt.Println(p1.firstname)
	fmt.Println(p1.lastname)
	fmt.Println(p1.age)
	fmt.Println(p1.location.city)
	fmt.Println(p1.location)

	// anonymous structs
	User := struct{
		username string
		email string
	}{
		username: "hitesh",
		email: "hitesh@gmail.com",
	}
	fmt.Println(User.email)

	fmt.Println(p1.fullname())

	//using type 
	num := myInt(-5)
	num1 := myInt(9)
	fmt.Println(num.ispositive())
	fmt.Println(num1.ispositive())
	fmt.Println(num.welcome())

	


}

//user defined type
	type myInt int

func (myInt) welcome() string{
	return "hello form myInt type"

}

func(i myInt) ispositive()bool{
	if i>0{
		return true
	}
	return false
}



