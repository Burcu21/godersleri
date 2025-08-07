package main

import "fmt"

func main() {
	x, y := 3, 7

	/* fmt.Printf("%T , %v \n", x == y, x == y)
	fmt.Printf("%T , %v \n", x != y, x != y)
	fmt.Printf("%T , %v \n", x < y, x < y)
	fmt.Printf("%T , %v \n", x > y, x > y)
	fmt.Printf("%T , %v \n", x >= y, x >= y)
	fmt.Printf("%T , %v \n", x <= y, x <= y)
	*/
	set1 := (x == y)
	set2 := (x < y)

	fmt.Printf("%v \n", !set1) // tersini döndürür

	fmt.Printf("%T , %v \n", set1, set1)
	fmt.Printf("%T , %v \n", set2, set2)

	fmt.Printf("%T , %v \n", (set1 && set2), (set1 && set2)) //and
	fmt.Printf("%T , %v \n", (set1 || set2), (set1 || set2)) // or

}
