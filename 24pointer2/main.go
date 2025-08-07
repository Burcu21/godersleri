package main

import "fmt"

/* func main() { // go pass by reference

	mySlc := []int{1, 10, 100}

	fmt.Println(mySlc)

	double(mySlc)

	fmt.Println(mySlc)  //değişir

}

func double(slc []int) {
	for i := 0; i < len(slc); i++ {
		slc[i] *= 2
	}
	fmt.Println(slc)

} */

/* func main() {  // go pass by value

	myArr := [3]int{1, 10, 100}

	fmt.Println(myArr)

	double(myArr)

	fmt.Println(myArr) //değişmez

}

func double(arr [3]int) {
	for i := 0; i < len(arr); i++ {
		arr[i] *= 2
	}
	fmt.Println(arr)

}
*/

/* func main() { // go pass by value

	x := 5
	fmt.Println(x)
	double(x)
	fmt.Println(x) //değişmez
}

func double(num int) {
	num *= 2
	fmt.Println(num)

} */

func main() { // go pass by value

	x := 5
	fmt.Println(x)
	double(&x)
	fmt.Println(x) //iki katını yazar
}

func double(num *int) {
	*num *= 2
	fmt.Println(num)
	fmt.Println(*num)

}
