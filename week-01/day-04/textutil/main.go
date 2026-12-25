package main


import (
	"strings"
	"fmt"
)



func main() {

	fmt.Println(TruncateRunes("Привет, мир!", 6))
	fmt.Println(TruncateRunes("Go🚀🔥!", 3))
	fmt.Println(TruncateRunes("Hi", 5))




}




func CountChars(s string) (bytesCount int, runesCount int) {
	count := 0
	for range s {
		count++
	}
	return len(s), count
}


func TruncateRunes(s string, maxRunes int) string {
	countRunes := 0
	for range s {
		countRunes++
	}


	if maxRunes <= 0 {
		return ""
	}

	if countRunes <= maxRunes {
		return s
	}

	var answer strings.Builder
	
	for _, r := range s {
		if maxRunes != 0 {
			answer.WriteRune(r)
			maxRunes--
		} else {
			break
		}
	}

	answer.WriteString("...")
	return answer.String()
}