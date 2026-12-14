package main

import "fmt"

func main() {

	// 1.1
	// объявить переменные всех основных типов, 3 способами var с типом var без типа
	// вывести значение через %T

	// var с типом
	var a int = 10
	var a32 int32 = 10
	var a64 int64 = 10
	var b string = "10"
	var c bool = true
	var d32 float32 = 3.14
	var d64 float64 = 3.14

	// var без типа
	var e = "10"
	var f = 10
	var g = false
	var h = 3.14

	// :=
	i := 10
	o := "10"
	p := true
	j := 3.14

	// вывод
	fmt.Printf("a %T = ", a)
	fmt.Printf("a32 %T = ", a32)
	fmt.Printf("a64 %T = ", a64)
	fmt.Printf("b %T = ", b)
	fmt.Printf("c %T = ", c)
	fmt.Printf("d32 %T = ", d32)
	fmt.Printf("d64 %T = ", d64)
	fmt.Printf("e %T = ", e)
	fmt.Printf("f %T = ", f)
	fmt.Printf("g %T = ", g)
	fmt.Printf("h %T = ", h)
	fmt.Printf("i %T = ", i)
	fmt.Printf("o %T = ", o)
	fmt.Printf("p %T = ", p)
	fmt.Printf("j %T = ", j)
}
