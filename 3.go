package main

import (
	"fmt"
	"time"
)

func main() {
	var N int
	_, err := fmt.Scanf("%d", &N)

	if err != nil {
		fmt.Printf("Cannot read %v", err.Error())
		return
	}
	c := make(chan int, 4)

	for i := 0; i < N; i++ {
		go func(in chan int) {
			for num := range in {
				fmt.Println(num)
				time.Sleep(500 * time.Millisecond)
			}
		}(c)
	}

	go func(out chan int) {
		for i := 0; i < 1_000_000; i++ {
			out <- i
		}
	}(c)

	time.Sleep(10 * time.Second)
	close(c)
}
