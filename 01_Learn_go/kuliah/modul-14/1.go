package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	jumlah := 0
	ganjil := true
	for i := 1; i <= n; i++ {
		if ganjil {
			jumlah++
		}
		ganjil = !ganjil
	}
	fmt.Printf("Terdapat %d bilangan ganjil\n", jumlah)
}
