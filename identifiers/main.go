package main

import "fmt"

var myVariable int = 10

const pi = 3.14

func myFunction() string {
	return "Hello "
}

type person struct {
	name string
	age  int
}

func main() {

	var p person
	p.name = "burcu"
	p.age = 21

	fmt.Println(myVariable)
	fmt.Println(pi)
	fmt.Println(myFunction())
	fmt.Printf("ad:%s, yaş:%d", p.name, p.age)

}
