package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	go chet(&wg)
	go nechet(&wg)

	wg.Wait()
}

func chet(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i <= 10; i += 2 {
		fmt.Println("Chet:", i)
	}
}

func nechet(wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 1; i < 10; i += 2 {
		fmt.Println("Nechet:", i)
	}
}
