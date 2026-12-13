package main

import "fmt"

func main() {
	var n, jumlah int
	fmt.Scan(&n)
	for i := 1; i <= n; i++ {
		if i%2 != 0 {
			jumlah++
		}
	}
	fmt.Println("Terdapat", jumlah, "bilangan ganjil")
}
