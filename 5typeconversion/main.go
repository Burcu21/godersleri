package main

import "fmt"

func main() {
	x := 10
	y := 10.8

	fmt.Printf("%v %T\n", x, x)
	fmt.Printf("%v %T\n", y, y)

	// fmt.Println(x + y) // hata alır çünkü aynı veri tipinde değiller

	// Type conversion
	fmt.Println(x + int(y))
	fmt.Printf("%v %T\n", y, y)           // veri tipşi değişmedi
	fmt.Printf("%v %T\n", int(y), int(y)) // y'yi int'e çevirdik

}

/* num1 := 170
	str1 := string(num1) //ascii karaktere çevirir

	fmt.Printf("%v %T\n", num1, num1)
	fmt.Printf("%v %T\n", str1, str1)
} */
