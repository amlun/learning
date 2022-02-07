package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("main start...")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		bcd()
		wg.Done()
	}()

	wg.Add(1)
	go func() {
		e()
		wg.Done()
	}()
	wg.Wait()
	fmt.Println("main done...")
}

func b() {
	fmt.Println("exec b start...")
	time.Sleep(2 * time.Second)
	fmt.Println("exec b done...")
}

func c() {
	fmt.Println("exec c start...")
	time.Sleep(1 * time.Second)
	fmt.Println("exec c done...")
}

func e() {
	fmt.Println("exec e start...")
	time.Sleep(1 * time.Second)
	fmt.Println("exec e done...")
}

func bcd() {
	ch := make(chan int)

	go func() {
		b()
		ch <- 1
	}()

	go func() {
		c()
		ch <- 2
	}()
	i := <-ch
	fmt.Println("receive ch ", i)
}
