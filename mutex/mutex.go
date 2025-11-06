package main

import (
	"fmt"
	"sync"
)

// mutex is used to avoid race condition and makes the goroutine to wait for previous thread to release task
func main() {
	reels := Post{views: 0}
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go reels.inc(&wg)
	}
	wg.Wait()
	fmt.Println(reels.views)

}

type Post struct {
	views int
	mu    sync.Mutex
}

// best practice is to only lock the resource not the whole functionality
func (p *Post) inc(wg *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wg.Done()
	}()
	p.mu.Lock()
	p.views += 1
}
