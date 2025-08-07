package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("bu satir gösterilecek")
	goto skip
	//fmt.Println("bu satır gösterilmeyecek")
skip:
	fmt.Println("bu satir da gösterilecek ama goto ile atladiğimiz satirdan sonra yazildi")

	fmt.Println(math.Sqrt(16)) //kök alır

	sehirler := map[string]string{ //karşı adres veriyor
		"dogu":  "van",
		"bati":  "izmir",
		"güney": "hatay",
		"kuzey": "samsun",
	}
	fmt.Println(sehirler["dogu"])

	num := []int{1, 2, 3, 4, 5}
	for i, v := range num {
		fmt.Printf("index: %d, value: %d\n", i, v)
	}

}
