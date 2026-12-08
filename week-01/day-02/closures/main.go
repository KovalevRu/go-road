package main


import (
	"fmt"
)


func NewRunningAvg()  func(int64) float64 {

	var sum int64
	var count int64

	return func(x int64) float64 {
		sum += x 
		count++
		return float64(sum) / float64(count)
	}

}


func NewRateQuota(limit int) func(cost int) bool {

	var remaining int

	if limit < 0 {
		remaining = 0
	} else {
		remaining = limit
	}


	return func(cost int) bool{

		if cost <= 0 || cost > remaining {
			return false
		}

		remaining -= cost
		return true

	}

}

func ClampSum(minVal, maxVal int64, nums ...int64) int64 {

	var sum int64 = 0

	for _, x := range nums {
		sum += min(max(minVal, x), maxVal)
	}

	return sum


}



func main() {

	avg := NewRunningAvg()
	fmt.Println(avg(10))

	avg2 := NewRunningAvg()
	fmt.Println(avg2(100))

	q:= NewRateQuota(10)
	fmt.Println(q(4))
	fmt.Println(q(7))

	ClampSum(0, 10, -5, 3, 15, 7)
	ClampSum(0, 10)
	ClampSum(-5, 5, -100, 100)
}
