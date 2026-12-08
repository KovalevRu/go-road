package main

import (
	"fmt"
)




func case4() int {

	res := 5

	defer func() {
		res += 10
	}()

	return res // в неименованной, под капотом создается отдельная ячейка и в нее кладут 5
	// Когда res += 10 происходит return уже это не важно, так как его значение в отдельной ячейке.
	// кстати vet ругается на это vet: defer/case4.go:16:3: expression in defer must be function call

}


func main() {
	fmt.Println(case4())

	for i := 1; i <= 3; i++ {
		defer fmt.Println(i) // 3, 2, 1 так как последний зашел и первым ушел.
	}
}