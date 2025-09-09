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
		// делаем полезную работу
		case num := <-in:
			fmt.Printf("%v doing some work %v\n", id, num)
			time.Sleep(1 * time.Second)
		// если пришел сигнал, то завершаем работу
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
		// если пришел сигнал, то завершаем работу
		case <-ctx.Done():
			fmt.Printf("Finishing supplier\n")
			return
		// иначе делаем полезную работу
		default:
			out <- cnt
			cnt += 1
		}
	}
}

func main() {
	// создаем контекст с завершенем про ctrl-c
	ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt)
	c := make(chan int, 10)
	defer close(c)
	var wg sync.WaitGroup

	// имитируем работу
	for i := 0; i < 10; i++ {
		wg.Go(func() { someFunc(ctx, c, i) })
	}

	wg.Go(func() { supplier(ctx, c) })

	// ждем когда все горутины выполнятся
	wg.Wait()
	fmt.Println("Done")
}
