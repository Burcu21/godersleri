package main

import "fmt"

func main() {

	//1.UYGULAMA 1 ile 10 arasındaki sayıları if yapısıyla tek ve çift olarak yazdırınız

	/* 	for i := 0; i <= 10; i++ {
		if i%2 == 0 {
			fmt.Println(i, "çift sayidir")
		} else {
			fmt.Println(i, "tek sayidir")
		}
	} */

	//2.UYGULAMA for yapısını kullanarak go'da olmayan while döngüsüne örnek veriniz

	/* x := 0
	for x < 10 {
		fmt.Println(x)
		x++
	} */

	//3.UYGULAMA switch falltrough ifadesini açıklayınız

	/* day := 5
	switch day {
	case 7:
		fmt.Println("pazar")
	case 6:
		fmt.Println("cumartesi")
	case 5:
		fmt.Println("cuma")
		fallthrough //sonraki ifadeyi de yazar
	case 4:
		fmt.Println("persembe")
	case 3:
		fmt.Println("carsamba")
	case 2:
		fmt.Println("sali")
	case 1:
		fmt.Println("pazartesi")

	} */

	//4.UYGULAMA Aşağıdaki if döngüsünü daha idiomatic hale getiriniz

	/* x := 20
	if x%2 == 0 {
		fmt.Println(x, "cifttir")
		return
	}
	fmt.Println(x, "tektir") */

	//5.UYGULAMA 1 ile 50 arasındaki asal sayıları gösteren program yazınız

	var x, y int
	for x = 2; x < 50; x++ {
		for y = 2; y < (x / y); y++ {
			if x%y == 0 {
				break
			}
		}
		if y > (x / y) {
			fmt.Printf("%d bir asal sayidir \n", x)
		}
	}

}
