package main

import (
	"fmt"
	"time"
)

func main() {
	// считываем число воркеров
	var N int
	_, err := fmt.Scanf("%d", &N)

	if err != nil {
		fmt.Printf("Cannot read %v", err.Error())
		return
	}

	// создаем канал
	c := make(chan int, 4)

	// создаем N воркеров
	for i := 0; i < N; i++ {
		go func(in chan int) {
			// считываем число из канала
			for num := range in {
				// выводим его и имитирум работу
				fmt.Println(num)
				time.Sleep(500 * time.Millisecond)
			}
		}(c)
	}

	// асинхронно пишем в канал
	go func(out chan int) {
		for i := 0; i < 1_000_000; i++ {
			out <- i
		}
	}(c)

	// ждем 10 секунд и завершаем работу
	time.Sleep(10 * time.Second)
	close(c)
}
