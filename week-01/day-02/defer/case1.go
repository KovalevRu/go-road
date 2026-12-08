package main


func main() {

	x := 10
	defer fmt.Println("case1: ", x)

	x = 42 

	// Выведет 10, так как defer получает свое значение во время объявления


}