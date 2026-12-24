package main

import (
	"fmt"
	"unsafe"
)

type Empty struct{}

type First struct { // здесь int игнорит пустую структуру и его адрес начала тот же
	A struct{}
	B int64
}

type Last struct { // здесь инт занимает 8 байт, а пустая структура сидит на 9 байте, что бы не вышла за границы структуры
	B int64			// компилятор выделяет ей доп 8 байт, и того структура весит 16 байт. (1 байт защиты и 7 выравнивание)/
	A struct{}     // так как int 64 = 8 байт, n = 8.
}

func main() {
	var f First
	var l Last

	fmt.Printf("Empty: Sizeof = %d (is zero: %v)\n\n", unsafe.Sizeof(Empty{}), unsafe.Sizeof(Empty{}) == 0)

	fmt.Printf("First (struct{} в начале):\n  Sizeof = %d\n  Offsetof(A) = %d\n  Offsetof(B) = %d\n\n",
		unsafe.Sizeof(f),
		unsafe.Offsetof(f.A),
		unsafe.Offsetof(f.B),
	)

	fmt.Printf("Last (struct{} в конце):\n  Sizeof = %d\n  Offsetof(B) = %d\n  Offsetof(A) = %d\n",
		unsafe.Sizeof(l),
		unsafe.Offsetof(l.B),
		unsafe.Offsetof(l.A),
	)
}
