package main

import (
	"fmt"
	"math"
)

func main() {
	var n int
	if _, err := fmt.Scan(&n); err != nil {
			log.Fatal(err)
		}
	

	if n <= 0 {
		return
	}

	var min int64 = math.MaxInt64
	var max int64 = math.MinInt64
	var sum int64

	var countOfEven int64
	var countOfOdd int64

	for i := 0; i < n; i++ {
		var x int64
		if _, err := fmt.Scan(&x); err != nil {
			log.Fatal(err)
		}

		if x < min {
			min = x
		}
		if x > max {
			max = x
		}

		if x%2 == 0 {
			countOfEven++
		} else {
			countOfOdd++
		}

		sum += x
	}


	fmt.Println("Min:", min)
	fmt.Println("Max:", max)
	fmt.Println("Sum:", sum)
	fmt.Println("Even:", countOfEven)
	fmt.Println("Odd:", countOfOdd)
}