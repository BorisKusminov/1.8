package main

import "fmt"

func apply(fn func(int) int, value int) int {
	return fn(value)
}
func main() {
	umnowenie := func(x int) int {
		return x * x
	}
	result := apply(umnowenie, 10) // результат *

	slowenie := func(x int) int {
		return x + x
	}
	result1 := apply(slowenie, 10) // результат +

	vichitanie := func(x int) int {
		return x - x
	}
	result2 := apply(vichitanie, 10) // результат -
	fmt.Println("Результат умножения:", result, "Результат сложения:", result1, "Результат вычитания:", result2)
}
