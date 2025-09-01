package main

import "fmt"

type Human struct {
	name string
	age  int8
}

func (h *Human) SayHello() {
	fmt.Printf("Hello, I am %v\n", h.name)
}

type Action struct {
	Human
	command string
}

func (a *Action) Do() {
	fmt.Printf("%v is %v\n", a.name, a.command)
}

func main() {
	var h = Human{"Adam", 20}
	h.SayHello()
	var a = Action{h, "going"}
	a.SayHello()
	a.Do()
}
