package main

import "fmt"

func sum(x, y int) int {
	return x + y
}

func merhaba() {
	fmt.Println("merhaba fonksiyonu")
}

func sum2(x, y int) {
	fmt.Println(x + y)
}

func merhaba2(name string, age int) {
	fmt.Printf("adim:%s yasim:%d", name, age)
}

func main() {

	fmt.Println(sum(5, 10))

	merhaba()

	sum2(2, 3)

	z := sum(3, 4)
	fmt.Println(z)

	merhaba2("Burcu", 21)
}
