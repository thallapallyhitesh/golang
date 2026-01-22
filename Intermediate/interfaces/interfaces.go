package main

import "math"

type geometry interface{
	area() float64
	perimeter() float64
}

type rect struct{
	width,height float64
}

type circle struct{
	radius float64
}

func (r rect) area() float64{
	return r.height * r.width
}

func (c circle) area() float64{
	return math.Pi * c.radius * c.radius
}



func main(){

}