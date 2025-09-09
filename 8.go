package main

import "fmt"

type Bitset int64

func (b *Bitset) set(i int, v bool) {
	if v {
		*b = *b | (1 << i)
	} else {
		*b = *b & (^(1 << i))
	}
}

func main() {
	var set Bitset
	fmt.Println(set) // 0
	set.set(2, true)
	fmt.Println(set) // 4
	set.set(1, true)
	fmt.Println(set) // 6
	set.set(2, false)
	set.set(0, true) // 3
	fmt.Println(set)
}
