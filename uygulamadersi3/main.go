package main

import "fmt"

func main() {

	// 1.UYGULAMA x = x - 10 vs x -=10

	/* x := 50
	   x -= 10
	   fmt.Printf("%T , %v \n", x, x)
	   x += 10
	   fmt.Printf("%T , %v \n", x, x)
	*/
	//2.UYGULAMA K= F - 32 / 1.8 + 273

	/* F := -40
	K := float64(F-32)/1.8 + 273
	fmt.Printf("%T , %v \n", K, K) */

	// 3.UYGULAMA
	/* age := 40
	   const myAge = age
	   fmt.Printf("%T , %v \n ", myAge, myAge) */ //hata verir

	/* const myAge = 40
	   fmt.Printf("%T , %v \n ", myAge, myAge) //hatasız çalışır */

	//4.UYGULAMA Sabitlerde Shadowing Kavramı çalışır mı?

	/* const x = 14 //shadowing görünmez sabit // çıktıda görünmez

	   func main() {
	   	const x = 24 //çıktıda bu görünür
	   	fmt.Printf("%T , %v \n", x, x) */

	//5.UYGULAMA const x =4, const y = 5.4 , x + y?

	/* const x = 4   //typeless
	const y = 5.4 //typeless

	fmt.Printf("%T , %v \n", x+y, x+y) //float64
	fmt.Printf("%T , %v \n", x, x)     //int
	fmt.Printf("%T , %v \n", y, y)     //float64 */

	//6.UYGULAMA const x float = 6.4 , y :=4 + x ,y?
	const x float64 = 6.4
	y := 4 + x
	fmt.Printf("%T , %v\n", y, y)

}
