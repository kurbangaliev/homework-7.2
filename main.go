package main

import (
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func generateNumbers(ch1 chan int) {
	for i := 1; i <= 10; i++ {
		ch1 <- i
		time.Sleep(1 * time.Second)
	}
	close(ch1)
}

func readNumbers(ch1 chan int) {
	for {
		val, ok := <-ch1
		if !ok {
			fmt.Println("Канал закрыт")
			break
		}
		fmt.Println(val)
	}
	defer wg.Done()
}

func main() {
	ch1 := make(chan int)
	go generateNumbers(ch1)
	wg.Add(1)
	go readNumbers(ch1)
	wg.Wait()
}
