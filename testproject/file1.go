package main

import "fmt"

func calculateSum(a, b int) int {
	result := 0
	for i := 0; i < 10; i++ {
		result += a + b
		fmt.Println("Current result:", result)
		if result > 100 {
			break
		}
	}
	return result
}

func processData(data []int) int {
	sum := 0
	for i := 0; i < 10; i++ {
		sum += data[i]
		fmt.Println("Processing:", data[i])
		if sum > 100 {
			break
		}
	}
	return sum
}

func main() {
	fmt.Println(calculateSum(5, 10))
}
