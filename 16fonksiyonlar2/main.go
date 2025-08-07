package main

import "fmt"

/* func result(grade int) string {
	if grade >= 50 {
		return "gectiniz"
		//burada println yazarsan yazdırmayacağı için hata verir
		//returnden dolayı görmez
	}
	return "kaldiniz"
	//fmt.Println("fonksiyon bitti") //yazdırmaz
} */

func bölme(bölünen, bölen int) (bölüm, kalan int) {
	bölüm = bölünen / bölen
	kalan = bölünen % bölen

	return bölüm, kalan
}

func main() {
	/* 	grade := 50

	   	fmt.Println(result(grade))

	   	var moment time.Time = time.Now() // Now: method
	   	fmt.Println(moment) */

	/* fmt.Print("lütfen bir sinav sonucu giriniz: ")
	reader := bufio.NewReader(os.Stdin)
	value, _ := reader.ReadString('\n') // _ blank indentifier
	fmt.Println(value) */

	bölüm, kalan := bölme(104, 5)
	fmt.Println("sayilarin bolumunun sonucu= ", bölüm, "\nsayilarin bolumundan kalan= ", kalan)

}
