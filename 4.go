package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"time"
)

func someFunc(ctx context.Context, in chan int, id int) {
	for {
		select {
		case num := <-in:
			fmt.Printf("%v doing some work %v\n", id, num)
			time.Sleep(1 * time.Second)
		case <-ctx.Done():
			fmt.Printf("Finishing %v\n", id)
			return
		}
	}
}

func supplier(ctx context.Context, out chan int) {
	cnt := 0
	for {
		time.Sleep(95 * time.Millisecond)
		select {
		case <-ctx.Done():
			fmt.Printf("Finishing supplier\n")
			return
		default:
			out <- cnt
			cnt += 1
		}
	}
}

func main() {
	ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt)
	c := make(chan int, 10)
	defer close(c)
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Go(func() { someFunc(ctx, c, i) })
	}

	wg.Go(func() { supplier(ctx, c) })

	wg.Wait()
	fmt.Println("Done")
}
