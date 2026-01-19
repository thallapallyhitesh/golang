package main

import (
	"fmt"
	"maps"
)

func main()  {
	fmt.Println("maps are unorder collection")

	// var mapname map[keytype]valuetype

	//using map variable
	mymap:= make(map[string]int)
	fmt.Println(mymap)
	mymap["key1"]=10
	mymap["code"]=18
	fmt.Println(mymap)
	fmt.Println(mymap["code"])


	delete(mymap,"key1")


	mymap["key1"]=10
	mymap["key2"]=11
	mymap["key3"]=12


	// clear(mymap)

	value,unkownvalue := mymap["key1"]
	fmt.Println(value)
	fmt.Println(unkownvalue) //gives true if value is present , and false there is no key in map

	myMap2 := map[string]int{"a": 1, "b": 2}
	fmt.Println(myMap2)

	myMap3 := map[string]int{"a": 1, "b": 2}

	if maps.Equal(myMap3, myMap2) {
		fmt.Println("myMap3 and myMap2 are equal")
	}


	var myMap4 map[string]string

	// if myMap4==nil{
	// 	fmt.Println("this is nil map")
	// }

	// for _, v := range myMap3 {
	// 	fmt.Println(v)
	// }

	

	myMap5 := make(map[string]map[string]string)
	myMap5["map1"] = myMap4
	fmt.Println(myMap5)



}