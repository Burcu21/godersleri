package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

//1.UYGULAMA İki rakam arasında toplama,çıkarma ve çarpma
//işleminin yapıldığı bir fonksiyon yazınız

/* func calculation(num1, num2 int) (int, int, int) {
	sum := num1 + num2
	dif := num1 - num2
	prod := num1 * num2

	return sum, dif, prod
}

func main() {

	x, y := 10, 4
	sum, dif, prod := calculation(x, y)
	fmt.Println("toplam", sum)
	fmt.Println("fark", dif)
	fmt.Println("carpim", prod)

}
*/
//2.UYGULAMA Kullanıcı tarafından girilen nota göre geçtiniz veya
//kaldınız geri dönüşünü yazdırınız

/* func getGrade() (int, error) {
	reader := bufio.NewReader(os.Stdin)

	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println(err)

	}
	input = strings.TrimSpace(input)
	num, err := strconv.Atoi(input)
	if err != nil {
		fmt.Println(err)
	}
	return num, nil
}

func main() {
	fmt.Print("lutfen aldiginiz notu giriniz: ")
	grade, _ := getGrade()

	var result string

	if grade >= 50 {
		result = "kazandiniz"
	} else {
		result = "kaldiniz"
	}
	fmt.Println(result)
} */

//3.UYGULAMA 1 ile 100 arasındaki bir sayıyı tahmin etme
// uygulaması yazınız. Toplam tahmin hakkınız 10 olsun.

func main() {
	target := numRand(1, 100)
	fmt.Println("1 ILE 100 ARASINDAKI SAYIYI BULMAYA CALISINIZ")

	reader := bufio.NewReader(os.Stdin)

	for attempts := 0; attempts < 10; attempts++ {
		fmt.Println(10-attempts, "hakkiniz kaldi")
		fmt.Print("lutfen tahminizi yaziniz: ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err)
		}
		input = strings.TrimSpace(input)
		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println(err)

		}
		if num > target {
			fmt.Println("tahmininiz daha buyuk , daha kucuk bir sayi giriniz.")

		} else if num < target {
			fmt.Println("tahmininiz daha kucuk , daha buyuk bir sayi giriniz.")
		} else {
			fmt.Println("dogru tahmin, hedef sayi ", target, "idi", attempts, "seferde buldunuz")
			break
		}
	}
}

func numRand(min, max int) int {
	rand.Seed(time.Now().Unix())
	return rand.Intn(max-min) + min
}
