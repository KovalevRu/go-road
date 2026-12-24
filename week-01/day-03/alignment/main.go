package main

import (
	"unsafe"
	"fmt"
)



type BadOrder struct {
	A bool
	B int32 // 3
	C bool
	D int32 // 2
	E bool
	F string // 1
	G uint8 // 4
}

type GoodOrder struct {
	A string
	B int32
	C int32
	D uint8
	E bool
	F bool
	G bool

}

func main() {


	g := GoodOrder{}
	b := BadOrder{}
	good := unsafe.Sizeof(GoodOrder{})
	bad := unsafe.Sizeof(BadOrder{})
	fmt.Println("Bad:", bad)
	fmt.Println("Good:", good)

	fmt.Println("Разница в sizeof на 10 лямах стркутур:", (bad - good) * 10000000)
	fmt.Println(unsafe.Alignof(GoodOrder{}))
	fmt.Println(unsafe.Alignof(BadOrder{}))

	fmt.Println("1",  unsafe.Offsetof(g.F))
	fmt.Println(unsafe.Offsetof(b.F))

}