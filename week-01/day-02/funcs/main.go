package main

import (
	"fmt"
	"errors"
	"strconv"
)




func SafeDiv(a, b int64) (int64, error) {

	if b == 0 {
		return 0, errors.New("Cannot divide by zero")
	}

	return a / b , nil


}

func SplitMoney(kopecks int64) (rub int64, kop int64) {

	return kopecks / 100, kopecks % 100

}

func ParsePositiveInt(s string) (int64, error) {

	parsed, err := strconv.ParseInt(s, 10, 64)

	if err != nil {
		return 0, err
	}

	if parsed <= 0 {
		return 0, errors.New("number must be > 0")
	}

	return parsed, err 

}

func main() {

	fmt.Println(SafeDiv(10, 2))
	fmt.Println(SafeDiv(10, 0))
	fmt.Println(SafeDiv(2, 10))
	
	fmt.Println(SplitMoney(300))
	fmt.Println(SplitMoney(3142))
	fmt.Println(SplitMoney(274))

	fmt.Println(ParsePositiveInt("64"))
	fmt.Println(ParsePositiveInt("Вау"))
	fmt.Println(ParsePositiveInt("142"))


}