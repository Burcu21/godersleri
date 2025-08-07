package main

import "fmt"

var funcVar = "Scope disindaki fonksiyon degisken"
var packVar = "Paket degiskeni" // tüm package içinde kullanılabilir
// var := packVar kullanılmaz paket değişkenleri için
func main() {
	var blockVar = "Blok degiskeni" // sadece kendi scope içinde yazdırabiliriz
	var funcVar = "Scope icindeki fonksiyon degisken"
	fmt.Println(packVar)
	fmt.Println(blockVar)
	funcVarfunc()
	fmt.Println(funcVar)

	if true {
		var blockVar2 = "İf içindeki blok degiskeni"
		fmt.Println(blockVar2) // sadece bu blok içinde geçerli
	}
}

func funcVarfunc() {
	fmt.Println(funcVar)

}
