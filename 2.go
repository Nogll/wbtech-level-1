package main

import (
	"fmt"
	"sync"
)

// Возводит в квадрат элементы на позициях start, start + 1 * skip, ...
func Sq(arr []int, start int, skip int) {
	for i := start; i < len(arr); i += skip {
		arr[i] = arr[i] * arr[i]
	}
}

func main() {
	var arr = []int{2, 4, 6, 8, 10}
	var wg sync.WaitGroup
	fmt.Println(arr)

	// колличесво параллельных задач
	skip := 2

	// создаем задачи
	for i := 0; i < skip; i++ {
		wg.Go(func() { Sq(arr, i, skip) })
	}

	// ждем выполнения
	wg.Wait()

	// выводим массив
	fmt.Println(arr)
}
