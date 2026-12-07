package main

import "fmt"

func main() {
	var httpAnswer int
	fmt.Scan(&httpAnswer)

	switch {
	case httpAnswer < 100 || httpAnswer > 599:
		fmt.Println("Invalid status code")
	case httpAnswer < 200: 
		fmt.Println("1xx: Informational")
	case httpAnswer < 300: 
		fmt.Println("2xx: Success")
	case httpAnswer < 400: 
		fmt.Println("3xx: Redirection")
	case httpAnswer < 500: /
		fmt.Println("4xx: Client Error")
	default: 
		fmt.Println("5xx: Server Error")
	}
}