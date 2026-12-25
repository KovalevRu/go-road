package main

import (
	"fmt"
	"runtime"
	"strings"
	"time"
)

func main() {
	n := 50000

	concatPlus(n)
	concatBuilder(n)
	concatBuilderGrow(n)
}

func concatPlus(n int) string {
	s := ""

	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	start := time.Now()

	for i := 0; i < n; i++ {
		s += "go"
	}

	elapsed := time.Since(start)
	runtime.ReadMemStats(&m2)

	fmt.Printf("Конкат: %v | Память: %.2f КБ (%.2f МБ) | Аллокаций: %d\n",
		elapsed,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024/1024,
		m2.Mallocs-m1.Mallocs,
	)
	return s
}

func concatBuilder(n int) string {
	var s strings.Builder

	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	start := time.Now()

	for i := 0; i < n; i++ {
		s.WriteString("go")
	}

	res := s.String()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m2)

	fmt.Printf("Билдер: %v | Память: %.2f КБ (%.2f МБ) | Аллокаций: %d\n",
		elapsed,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024/1024,
		m2.Mallocs-m1.Mallocs,
	)
	return res
}

func concatBuilderGrow(n int) string {
	var s strings.Builder

	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	start := time.Now()

	s.Grow(n * 2)
	for i := 0; i < n; i++ {
		s.WriteString("go")
	}

	res := s.String()
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m2)

	fmt.Printf("Билдер с гроу: %v | Память: %.2f КБ (%.2f МБ) | Аллокаций: %d\n",
		elapsed,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024,
		float64(m2.TotalAlloc-m1.TotalAlloc)/1024/1024,
		m2.Mallocs-m1.Mallocs,
	)
	return res
}


//Конкат: 177.565562ms | Память: 2592594.13 КБ (2531.83 МБ) | Аллокаций: 50072
//Билдер: 91.329µs | Память: 502.75 КБ (0.49 МБ) | Аллокаций: 24 микросекунды
//Билдер с гроу: 62.076µs | Память: 104.00 КБ (0.10 МБ) | Аллокаций: 1 микросекунды