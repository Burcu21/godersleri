package main

import "fmt"

func main() {

	/* for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
	for i := 0; i <= 10; i += 5 {
		fmt.Println(i)
	}
	i := 7
	for ; i <= 10; i++ {
		fmt.Println(i)
	} */
	/* for {    //durmadan çalışır ctrl +c ile döngüden çıkılır
		fmt.Println("adim burcu")
	} */

	/* i = 10
	for i >= 0 {
		fmt.Println(i)
		i--
	} */

	/* for i := 0; i <= 10; i++ {
		if i%3 == 0 {
			continue // sağladığı değeri atlar
		}
		fmt.Println(i)
	} */

	for i := 0; i <= 10; i++ {
		if i == 3 {
			break // sağladığı değerde döngüyü bitirir
		}
		fmt.Println(i)
	}
}
