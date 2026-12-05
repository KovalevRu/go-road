package main

import (
	"bufio"
	"fmt"
	"os"
)

// Шаблон быстрого ввода-вывода для Яндекс.Контеста, Т-Банка и Ozon Route 256.
// Никогда не используй голый fmt.Scan / fmt.Println в цикле на N >= 10^5 — словишь TL.
func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	fmt.Fprintln(out, n)
}
