package main

import "fmt"

func main() {

	grade := 3

	switch grade {
	case 5:
		fmt.Println("pekiyi")
	case 4:
		fmt.Println("iyi")
	case 3:
		fmt.Println("orta")
		y := 70
		fmt.Println(y) //değişkenler aynı case içinde olmalı
	case 2:
		fmt.Println("gecer")
	case 1:
		fmt.Println("basarisiz")
	default:
		fmt.Println("yanlis deger")
	}

}
