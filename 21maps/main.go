package main

import "fmt"

func main() {
	myMap := map[string]int{
		"ahmet":   40,
		"ayse":    30,
		"selim":   20,
		"mustafa": 45,
	}
	/* fmt.Println(myMap)
	fmt.Println(myMap["ahmet"], myMap["selim"]) */

	//fmt.Println(myMap["aslı"])//0 değeri döndürür çünkü böyle bir değer yok
	fmt.Println(myMap)
	/* value, ok := myMap["ahmet"]
	fmt.Println(value, ok) */

	/* _, ok := myMap["ahmet"]
	fmt.Println(ok) */

	myMap["burcu"] = 100
	fmt.Println(myMap)

	delete(myMap, "ayse")
	fmt.Println(myMap)

	m := myMap
	fmt.Println(m)
	//değişiklikler tutulur
	myMap["duygu"] = 100
	fmt.Println(m)

}
