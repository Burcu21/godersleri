package main

import "fmt"

func main() {
	/* 	cities := [...]string{"istanbul", "Hatay", "İzmir", "Muğla"}
	   	fmt.Println(cities)
	   	fmt.Println(cities[0])
	   	fmt.Println(cities[3])

	   	fmt.Println(len(cities)) */

	/* var myArr [5]int
	fmt.Println(myArr)

	myArr[0] = 100
	fmt.Println(myArr)

	myArr[len(myArr)-1] = 100
	fmt.Println(myArr)
	*/

	/* cities := [...]string{"istanbul", "Hatay", "İzmir", "Muğla"}

	cities[0] = "Ankara"
	for i := 0; i < len(cities); i++ {
		fmt.Println(i, cities[i])
	} */

	/* myArr := [10]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

		myArr = mySquare(myArr)

		fmt.Println(myArr)

	}
	func mySquare(arr [10]int) [10]int {

		for i := 0; i < len(arr); i++ {
			arr[i] = arr[i] * arr[i]
		}
		return arr
	}
	*/
	cities := [...]string{"istanbul", "Hatay", "İzmir", "Muğla"}

	for index, city := range cities {
		fmt.Println(index, city)
	}

	/* for _, city := range cities {
		fmt.Println(city)
	} */
}
