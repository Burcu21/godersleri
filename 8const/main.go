package main

import (
	"fmt"
	"math"
)

const d = 2.13

func main() {
	const a = 10
	const b = 20
	c := a + b

	fmt.Println("Toplam:", c)
	//a = 30 kabul edilmedi çünkü const değişkenler sabit değerlerdir.
	fmt.Printf("a'nın değeri:%d\nb'nin değeri:%d\n", a, b)
	fmt.Printf("d'nin değeri:%.2f\n", d)

	r := 3.0
	const pi float64 = 3.14
	areaOfCircle := pi * (math.Pow(r, 2))
	fmt.Println(areaOfCircle)

	const x int = 2
	const y int = 3
	const z string = "test"
	const t bool = false

	fmt.Printf("%T , %v\n", x, x)
	fmt.Printf("%T , %v\n", y, y)
	fmt.Printf("%T , %v\n", z, z)
	fmt.Printf("%T , %v\n", t, t)
	fmt.Printf("%T , %v\n", (x + y), (x + y)) //hata vermez

	//const --> compile time
	//var --> run time

	//const x = math.Pow(3, 4) // hata verir
	// x ++ // hata verir
	// const x = y // hata verir
	// const değersiz çalıştırılmaz

}
