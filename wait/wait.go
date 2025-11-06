package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(1)
		go task(i, &wg)
	}
	wg.Wait()
}

func task(i int, wg *sync.WaitGroup) {

	fmt.Println("doing task", i)
	defer wg.Done()
}
