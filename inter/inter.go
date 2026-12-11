package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Dog struct{}

func (Dog) Speak() string {
	return "Woof"
}

type Cat struct{}

func (Cat) Speak() string {
	return "Meow"
}

func say(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	say(Dog{})
	say(Cat{})
}
