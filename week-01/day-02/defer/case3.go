package main



func case3() (res int) {

	defer func() {
		res += 10
	}()
	return 5 // здесь фактически 5 это res, а значит после return 5, вызывается defer до возврата из функции
	// и делает 5 + 10, получается return 15

}


func main() {

	fmt.Println(case3())


}