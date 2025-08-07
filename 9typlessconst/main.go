package main

import "fmt"

func main() {

	const x = 5
	var y int16 = 12
	fmt.Printf("%T , %v \n", x, x)
	fmt.Printf("%T , %v \n", y, y)
	fmt.Printf("%T , %v \n", (x + y), (x + y)) // type converion // int16(x)+y
	fmt.Printf("%T , %v \n", x, x)

	const z = int16(5.2 + 4.8)
	fmt.Printf("%T , %v \n", z, z)

}
