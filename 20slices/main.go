package main

import "fmt"

func main() {

	/* mySlc := []int{1, 2, 3}
	fmt.Println(mySlc)
	fmt.Println(len(mySlc)) */

	/* var mySlc []int = make([]int, 4)
	fmt.Println(mySlc)
	mySlc[0] = 10
	fmt.Println(mySlc)
	*/
	/* myArr := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(myArr)
	//sadece myArr2 de değer değişir
	myArr2 := myArr
	fmt.Println(myArr2)
	myArr2[0] = 100
	fmt.Println(myArr2)
	fmt.Println(myArr)  */
	/*
		underArray := [...]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		fmt.Println(underArray)

		mySlc := underArray[2:5]
		fmt.Println(mySlc)
		mySlc2 := underArray[:6]
		fmt.Println(mySlc2)
		mySlc3 := underArray[3:]
		fmt.Println(mySlc3)
		mySlc4 := underArray[:]
		fmt.Println(mySlc4)
		//slices da bir sayıyı değişitrdiğinde ona bağlı diğer sliceslarda değişir
		fmt.Println(mySlc)
		mySlc[0] = 100
		fmt.Println(mySlc)
		fmt.Println(mySlc2)
		fmt.Println(mySlc4)

		mySlc = append(mySlc, 10, 11, 12)
		fmt.Println(mySlc)

		mySlc[1] = 100
		fmt.Println(mySlc)
		fmt.Println(mySlc2) */

	/* mySlc := []int{1, 2, 3}
	mySlc2 := []int{4, 5}

	mySlc = append(mySlc, mySlc2...)
	fmt.Println(mySlc) */

	mySlc := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(mySlc)
	/* mySlc = mySlc[2:]//İlk iki karakteri siler
	fmt.Println(mySlc) */
	mySlc = mySlc[:len(mySlc)-3] //Son üç karakteri siler
	fmt.Println(mySlc)

	var mySlc55 []int = make([]int, 4)
	fmt.Println(mySlc55)
	fmt.Printf("%#v", mySlc55)

}
