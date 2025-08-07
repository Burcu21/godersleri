package main

import "fmt"

func main() {
	x := 10

	if x := -3; x%2 == 0 { // bu x if bloğunda olduğu için sadece if için çalışır
		fmt.Println(x, "çift sayidir")
	} else if x < 0 {
		fmt.Println(x, "negatif sayidir")
	} else {
		fmt.Println(x, "tek sayidir")
	}

	fmt.Println(x)

	x = -25

	if x < 0 {
		fmt.Println(x, "negatif sayidir")
		fmt.Println("Adim Burcu")

	} else {
		if x%2 == 0 {
			fmt.Println(x, "pozitif sayidir")

		} else {
			fmt.Println(x, "tek sayidir")

		}
	}
}
