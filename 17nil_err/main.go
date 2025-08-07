/* package main

import (
	"errors"
	"fmt"
)

func evenNum(num int) (int, error) {
	if num%2 != 0 {
		return 0, errors.New("HATA: Cift sayi girmediniz")
	}
	return num, nil
}

func main() {
	result, err := evenNum(11)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Girdiginiz sayi: ", result)
	}
}
*/

/*
	package main

import (

	"errors"
	"fmt"
	"math"

)

	func sRoot(num float64) (float64, error) {
		if num < 0 {
			return 0, errors.New("negatif sayilarin karakoku alinmaz")
		}
		return math.Sqrt(num), nil
	}

	func main() {
		result, err := sRoot(16)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println(result)
		}
	}
*/
package main

import (
	"fmt"
	"os"
)

func main() {

	file, err := os.Open("test.txt")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("dosyamiz", file)
	}
}
