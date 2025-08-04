package main

import "fmt"

// Функция sumAll принимает переменное число аргументов типа int
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}
func main() {
	// Примеры использования функции
	fmt.Println(sumAll(1, 2, 3))        // 6
	fmt.Println(sumAll(10, 20, 30, 40)) // 100
	fmt.Println(sumAll(5))              // 5
	fmt.Println(sumAll())               // 0
	fmt.Println(sumAll(1, 2, 3))        // 6
	fmt.Println(sumAll(10, -2, 4, 7))   // 19
	// Можно передать слайс, используя распаковку
	nums := []int{2, 4, 6, 8}
	fmt.Println(sumAll(nums...)) // 20
}
