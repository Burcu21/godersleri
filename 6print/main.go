package main

import "fmt"

var surname string = "Girgin"

func main() {
	var name string = "Burcu"

	fmt.Println("Hello, World!")
	fmt.Print("Hello, World!\n")
	fmt.Printf("Hello %s", name)

	name2, age := "Burcu", 21
	fmt.Printf("\n%s is %d years old.\n", name2, age)
	fmt.Print(name2, " ", age)

	fmt.Printf("\n%s %s\n", name, surname)

	/*
		 var URL //url ile aynı değil
		var HTTP // http ile aynı değil
	*/
}
