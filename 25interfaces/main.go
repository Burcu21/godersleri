package main

import (
	"fmt"
	"math"
)

type rectangle struct {
	a, b int
}

func (r rectangle) display() {
	fmt.Println("Kenar uzunluklari: ", r.a, " ve ", r.b, "olan dikdörtgen")
}
func (r rectangle) area() int {
	return r.a * r.b
}
func (r rectangle) circumference() int {
	return 2 * (r.a + r.b)
}

type circle struct {
	r float64
}

func (c circle) area() float64 {
	return math.Pi * c.r * c.r
}
func (c circle) circumference() float64 {
	return 2 * math.Pi * c.r
}

type shape interface {
	area() float64
	circumference() float64
}

func interfaceFunc(i shape) {
	fmt.Println(i)
	fmt.Println(i.area())
	fmt.Println(i.circumference())
	fmt.Printf("%T", i)

}

func main() {
	r1 := rectangle{3, 8}
	r1.display()
	fmt.Println("alani: ", r1.area())
	fmt.Println("cevresi: ", r1.circumference())

	//interfaceFunc(r1)

	c1 := circle{5}
	interfaceFunc((c1))

}
