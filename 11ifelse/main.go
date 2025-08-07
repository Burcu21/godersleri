package main

import "fmt"

func main() {
	//atanan değer doğru kabul edilir
	x := 27

	if !false {
		fmt.Println(x, "Tek sayidir")

	}
	if 5 > 3 {
		fmt.Println("mesaj gosterilecek")

	}
	x = -3

	if x%2 == 0 {
		fmt.Println(x, "çift sayidir")
	} else if x < 0 {
		fmt.Println(x, "negatif sayidir")
	} else {
		fmt.Println(x, "tek sayidir")
	}
}
