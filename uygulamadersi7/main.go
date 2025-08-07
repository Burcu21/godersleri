package main

import "fmt"

//1.UYGULAMA Underlying type 'int' olacak şekilde kendi veri tipinizi oluşturunuz
//veri tipi ve değerini '10' olarak yazdırınız

/* type myType int

func main() {

	var x myType = 10
	fmt.Printf("%T, %v", x, x)
} */

//2.UYGULAMA Başlangıç değeri ile 10 olan bir değişkeni oluşturun sonrasında
//bulunduğu adres üzerinden y değişkenini tanımlayıp x değerini 20 yapınız

/* func main() {
	x := 10
	fmt.Println(x)

	y := (&x)
	fmt.Println(x)

	*y = 20
	fmt.Println((*y))

	fmt.Println(x)
} */

//3.UYGULAMA Underlying type struct olan Rectangle type oluşturunuz.
//display , area , circumference metodlarını yazınız

/* type rectangle struct {
	a, b int
}

func (r rectangle) display() {
	fmt.Println("Kenar uzunluklari: ", r.a, " ve ", r.b, "olan dikdörtgen")
}
func (r rectangle) area() int {
	return r.a * r.b
}
func (r rectangle) circumference() int {
	return 2 * (r.a + r.b)
}
func main() {
	r1 := rectangle{3, 8}
	r1.display()
	fmt.Println("alani: ", r1.area())
	fmt.Println("cevresi: ", r1.circumference())

} */

//4.UYGULAMA family aile bireyleri şeklinde veri tipini oluşturalım, underlying struct. Aile bireylerinin hepsini
//farklı şekilde tanımlayınız. Sonrasında for döngüsünde yazdırınız. field age, name, isMarried field.

type family struct {
	name      string
	age       int
	isMarried bool
}

func showFamily() []family {
	family1 := family{
		name:      "burcu",
		age:       21,
		isMarried: false,
	}
	family2 := family{
		name: "seren",
		age:  25,
	}
	family3 := family{
		"duygu",
		40,
		true,
	}
	var family4 family
	family4.name = "nazife"
	family4.age = 50
	family4.isMarried = true

	return []family{family1, family2, family3, family4}
}
func main() {
	families := showFamily()
	for i := 0; i < len(families); i++ {
		fmt.Printf("%v, %T\n", families[i], families[i])
	}
}
