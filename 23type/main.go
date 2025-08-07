package main

import "fmt"

type mile float64

//type kilometer float64

func main() {
	/* f1 := float64(4.4)

	fmt.Println()
	fmt.Printf("%T , %0.2v", (m1 + mile(f1)), (m1 + mile(f1)))
	fmt.Println()
	fmt.Printf("%T , %0.2v", (float64(m1) + f1), (float64(m1) + f1)) */

	var m1 mile = 3.2
	fmt.Println(m1)
	fmt.Printf("%T , %v", m1, m1)

	fmt.Println()

	m2 := mile(4.6)

	fmt.Println(m1 + m2)
	fmt.Printf("%.2f", (m1 * m2))

	/* k1 := kilometer(7.8)
	fmt.Printf("%T , %v", k1, k1)

	fmt.Println(m1 + k1) */

}
