package main

import "fmt"

func main() {
	var a int = 10
	b := 20
	var c int = 7
	var d, e, f = 1, 2, 3
	var name string = "burcu"
	var soyad string
	var isStudent bool
	name2, surname := "Burcu", "Girgin"

	var (
		h int     = 21
		i float64 = 30.04
		j string  = "Merhaba"
	)

	g := a + b + c + d + e + f

	fmt.Printf("a: %d, b: %d, c: %d, d: %d, e: %d, f: %d\n", a, b, c, d, e, f)

	fmt.Println("Toplam:", g)

	fmt.Println("ad:", name)

	soyad = "girgin"
	fmt.Println("Soyad:", soyad)

	isStudent = true
	fmt.Println("Öğrenci mi:", isStudent)

	fmt.Println("Adi ve Soyadi:", name2, surname)

	fmt.Println(j, name2, surname, h, i)

}
