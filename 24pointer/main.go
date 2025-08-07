package main

import "fmt"

//bir değişkenin adresini tutan değişkendir pointer
func main() {
	/* name := "burcu"

	fmt.Println(name)
	fmt.Println(&name)  */ // & adres operatötü hafızada yerini tutar

	/* x := 22
	fmt.Println(x)  // 22
	fmt.Println(&x) */ // 22nin adresi
	/* fmt.Println(*(&x))    // 22
	fmt.Println(&(*(&x))) // 22nin adresi
	fmt.Println(*(&(*(&x)))) // 22 */

	/* fmt.Printf("%T , %v\n", x, x)
	fmt.Printf("%T , %v\n", &x, &x) */

	/* y := &x //var ile yazamazsın
	fmt.Println(y)
	fmt.Printf("%T , %v\n", &y, &y) */

	/* z := &name
	fmt.Printf("%T , %v\n", &z, &z) */

	x1 := 10
	x2 := &x1
	fmt.Println(x1, x2)
	fmt.Println(x1, *x2)

	*x2 = 3
	fmt.Println(x1, *x2)

	x3 := &x1
	*x3 = 5
	fmt.Println(x1, *x2, *x3)

	//slice pass by refernce // slice da başka bir değişken üzerinden atanan
	// değer eski değerin yerini alır

	//array pass by value // başka bir değer üzerinden değer atandığında
	// array değerleri değişmez

}
