package main

import "fmt"

type person struct {
	name      string
	age       int
	dogumyili int
	cocuklar  []string
}

type manager struct {
	person
	hasdegree bool
}

func printperson2(per person) {
	fmt.Println("personel adi", per.name)
	fmt.Println("personel yaşi", per.age)
	fmt.Println("personel doğum yili", per.dogumyili)
}
func main() {
	var person1 person
	var person2 person
	person1.name = "burcu"
	person1.age = 21
	person1.dogumyili = 2004
	person2.name = "seren"
	person2.age = 26
	person2.dogumyili = 1999
	var manager1 manager

	person3 := person{
		name:      "duygu",
		age:       27,
		dogumyili: 1998,
		cocuklar: []string{
			"elis",
			"duru",
		},
	}

	fmt.Printf("%#v \n", person1)

	fmt.Println("personel adi", person1.name)
	fmt.Println("personel yaşi", person1.age)
	fmt.Println("personel doğum yili", person1.dogumyili)

	printperson2(person2)

	fmt.Println(person3)

	/* 	fmt.Println(person1)
	   	person1 = person2
	   	fmt.Println(person2)
	   	person2.name = "burçin"
	   	fmt.Println(person2)
	   	fmt.Println(person1) */

	manager1 = manager{
		person: person{
			name:      "zeynep",
			age:       24,
			dogumyili: 2001,
		},
		hasdegree: true,
	}
	fmt.Println(manager1)

	//anonim struct

	theBoss := struct {
		name  string
		money bool
	}{name: "THE BOSS", money: true}
	fmt.Println(theBoss)
}
