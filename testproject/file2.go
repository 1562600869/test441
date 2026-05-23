package main

import "fmt"

func computeTotal(x, y int) int {
	total := 0
	for i := 0; i < 10; i++ {
		total += x + y
		fmt.Println("Current total:", total)
		if total > 100 {
			break
		}
	}
	return total
}

func calculateAverage(numbers []int) float64 {
	sum := 0
	count := 0
	for _, num := range numbers {
		sum += num
		count++
	}
	return float64(sum) / float64(count)
}

func main() {
	fmt.Println(computeTotal(3, 7))
}
