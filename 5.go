package main

import (
	"context"
	"fmt"
	"time"
)

func reader(ctx context.Context, in chan int) {
	for {
		select {
		case num := <-in:
			fmt.Printf("Processing input %v\n", num)
		case <-ctx.Done():
			fmt.Println("Stopping reading")
			break
		}
	}
}

func supplier(ctx context.Context, out chan int) {
	var cnt int
	for {
		select {
		case <-time.After(time.Second):
			out <- cnt
			cnt += 1
		case <-ctx.Done():
			fmt.Println("Stopping writing")
			break
		}
	}
}

func main() {
	var c = make(chan int)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	go reader(ctx, c)
	go supplier(ctx, c)

	<-ctx.Done()
}
