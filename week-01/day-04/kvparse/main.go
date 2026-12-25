package main

import (
	"strings"
	"errors"
	"bufio"
	"fmt"
	"os"
	"strconv"
)


func main() {
	f, err := os.ReadFile("data.txt")

	if err != nil {
		fmt.Println("Ошибка при чтении файла:", err)
		os.Exit(1)
	}
	report, badCount := ParseConfig(string(f))
	fmt.Print(report)
	fmt.Print("Кол-во ошибок:", badCount, "\n")

}




func ParseKV(raw string) (key string, val string, err error) {
	
	raw = strings.TrimSpace(raw) // Дублирую ParseKV, т.к функция публична, она должна мочь работать отдельно от PraseConfig

	if raw == "" || strings.HasPrefix(raw, "#") {
		return "", "", nil
	}


	k, v, found := strings.Cut(raw, "=")
	
	if 	!found && !strings.HasPrefix(k, "#") && k!= ""{
		return k, v, errors.New("Не найдена =")
	}

	k = strings.TrimSpace(k)
	v = strings.TrimSpace(v)

	if k == "" {
		return k, v, errors.New("Нет ключа") 
	}	


	return k, v, nil
}




func ParseConfig(input string) (report string, badCount int) {

	var reportBuilder strings.Builder
	scanner := bufio.NewScanner(strings.NewReader(input))

	numberOfLine := 0 // Что бы корректно считать строки

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		k, v, error := ParseKV(line)


		if k == "" && v == "" && error == nil { // Скип пустых и комментов
			numberOfLine++
			continue
		}


		if error == nil {
			numberOfLine++
			reportBuilder.WriteString("[OK] ")
			reportBuilder.WriteString(k)
			reportBuilder.WriteString(" -> ")
			reportBuilder.WriteString(v)
			reportBuilder.WriteString("\n")
		} else {
			badCount++
			numberOfLine++
			reportBuilder.WriteString("[ERR line ")
			reportBuilder.WriteString(strconv.Itoa(numberOfLine))
			reportBuilder.WriteString("] ")
			reportBuilder.WriteString(error.Error())
			reportBuilder.WriteString("\n")
		}

	}

	if err := scanner.Err(); err != nil {
		badCount++
		reportBuilder.WriteString(err.Error())
		reportBuilder.WriteString("\n")
	}

	return reportBuilder.String(), badCount
}