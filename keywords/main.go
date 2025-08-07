package main

import (
	"fmt"
	"time"
)

/* keywords:
break,continue,fallthrough,default,
make,defer,len,cap,
func,go,time,map*/

func function() string {
	return "Hello from function"
}

func hello() {
	fmt.Println("Hello from hello function")
}

func main() {
	a := []int{1, 2, 3, 4, 5}
	for i, v := range a {
		/* 	if i%2 == 0 {
			break
		} */
		if i == 3 {
			continue
		}

		fmt.Println("Index:", i, "Value:", v)
	}
	fmt.Println("Loop completed")

	switch a[0] {

	case 1:
		fmt.Println("i is one")
		fallthrough //sonraki adresi de çağırır
	case 2:
		fmt.Println("i is two")
	case 3:
		fmt.Println("i is three")
	case 4:
		fmt.Println("i is four")
	case 5:
		fmt.Println("i is five")
	default:
		fmt.Println("i is greater than five")
	}

	a = make([]int, 5)
	fmt.Printf("Length of a: %d\ncap of a: %d\n", len(a), cap(a))

	fmt.Println("baslangic")
	defer fmt.Println("ertelenmis mesaj") //defer mesajı en sona yazar
	fmt.Println("Bitis")

	for n := 0; n < 5; n++ {
		if n < 3 {
			fmt.Println("a 3ten kucuk")
		} else {
			fmt.Println("a 3ten buyuk")
		}

	}
	fmt.Println(function())

	go hello()
	time.Sleep(1 * time.Second)

}
