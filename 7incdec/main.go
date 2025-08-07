package main

import "fmt"

// addition + : 15 + 10 => 15,10 operand , + operator
// substruction -
//product *
// division /
// remainder %

func main() {

	x, y := 15, 10

	fmt.Printf("%T , %v \n", (x + y), (x + y))
	fmt.Printf("%T , %v \n", (x - y), (x - y))
	fmt.Printf("%T , %v \n", (x * y), (x * y))
	fmt.Printf("%T , %v \n", (x / y), (x / y))
	fmt.Printf("%T , %v \n", (9.0 / 3), (9.0 / 3))
	fmt.Printf("%T , %v \n", (x % y), (x % y)) //kalanı gösterir

	z := 5 / 2 //tam kısmını alır yani cevabı 2
	fmt.Printf("%T, %v\n", z, z)

	v := 5.0 / 2 // birinci sayı ondalıklı olduğu için float olur
	fmt.Printf("%T, %v\n", v, v)

	//Increment ++ , Decrement --

	f := 10
	fmt.Println(f)

	f = f + 1
	fmt.Println(f)

	f++
	fmt.Println(f)

	//	fmt.Println(f++)  // yanlış

	g := 10
	fmt.Println(g)

	g = g - 1
	fmt.Println(g)

	g--
	fmt.Println(g)

	//	fmt.Println(g--)  // yanlış

}
