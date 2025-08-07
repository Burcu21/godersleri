package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func main() {

	wg.Add(1)

	go printX()
	wg.Wait()
	//fmt.Println()
	go printY()
	time.Sleep(time.Second) //eş zamanlı çalışmayı sağlar

}
func printX() {
	for i := 0; i < 20; i++ {
		fmt.Print("X")
	}
	wg.Done()
}
func printY() {
	for i := 0; i < 20; i++ {
		fmt.Print("Y")
	}
}
