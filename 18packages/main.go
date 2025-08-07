package main

import (
	"dersler/merhabapckg"
	"fmt"
)

func main() {
	/* fmt.Println(strings.ToUpper("selam"))

	fmt.Println(merhabapckg.Merhaba())

	var num1, num2 int

	fmt.Print("Birinci sayiyi girin: ")
	fmt.Scan(&num1)

	fmt.Print("İkinci sayiyi girin: ")
	fmt.Scan(&num2)

	toplam := merhabapckg.Sum(num1, num2)

	fmt.Printf("Toplam: %d\n", toplam) */

	fmt.Println("lütfen celcius dereceyi girin: ")
	celcius, err := merhabapckg.Getcelcius()
	if err != nil {
		fmt.Println(err)
	}
	fahrenheit := (celcius * 9 / 5) + 32
	fmt.Println(celcius, "Celcius derecesi: ", fahrenheit, "Fahrenheit derecesine eşittir")
}
