package main

import "fmt"

func main() {

	//1.UYGULAMA değişken oluşturma

	/* var studentName string = "Burcu"
	var grade int = 70
	var isPassed bool = true */

	/* studentName := "Burcu"
	grade := 70
	isPassed := true

	fmt.Println("Öğrenci Adi:", studentName)
	fmt.Println("Not:", grade)
	fmt.Println("Sinavi geçti mi?:", isPassed) */

	//2.UYGULAMA tüm değişkenleri tek satırda yazma
	/*
		var studentName, grade, isPassed = "Burcu", 70, true
		fmt.Println("Öğrenci Adi:", studentName)
		fmt.Println("Not:", grade)
		fmt.Println("Sinavi geçti mi?:", isPassed) */

	//3.UYGULAMA  declaration, assign, initialization, initial value kavramlarını açıklama

	/* var studentName string // declaration
	studentName = "Burcu"  // assign // initial value(ilk değer)
	studentName = "Burcu Girgin" // second assign
	fmt.Println(studentName) // initialization */

	//4.UYGULAMA := ve = arasındaki fark

	studentName := "Burcu"
	//studentName:="Burcu Girgin" // hata verir çünkü iki kere := kullanılmaz aynı değişkene
	fmt.Println(studentName)
	studentName = "Burcu Girgin" // bir kere := kullandıktan sonra değişkeni değiştirmek için = kullanılır
	fmt.Println(studentName)

	//var studentName:= "burcu"//yazamayız ama
	studentName, surname := "Burcu", "Girgin" // birden çok değişken içinde kullanabiliriz
	fmt.Printf("Öğrenci Adi:%s\nÖğrenci Soyadi:%s\n", studentName, surname)

}
