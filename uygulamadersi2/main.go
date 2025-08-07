package main

import (
	"fmt"
	"strconv"
)

//1.UYGULAMA int x, float64 y type conversion sample

func main() {

	/* x := 75
	var y float64
	y = float64(x)
	fmt.Println(y) */

	//2.UYGULAMA multiple assing sample x,y =y,x

	/* x := 5
	y := 10
	fmt.Println("x:", x, "y:", y)
	x, y = y, x
	fmt.Println("x:", x, "y:", y) */

	//3.UYGULAMAnon english variable names
	// değişkenlerde dil önemli değildir
	/* yaş := 40
	fmt.Println(yaş)

	имя := "знак зодиака"
	fmt.Println(имя) */

	//4.UYGULAMA shadowing kavramı
	/* x := 5
	if true {
		x = 10
		x++
		fmt.Println("if icindeki x:", x)
	}
	fmt.Println("if disindaki x:", x) */

	//5.UYGULAMA 40 as a string
	/*
		x := 65
		s := string(x)

		fmt.Printf("%v %T\n", x, x)
		fmt.Printf("%v %T\n", s, s)
	*/
	x := 65
	y := strconv.Itoa(x)
	fmt.Printf("%v %T\n", y, y)
}
