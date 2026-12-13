package main

import "fmt"

func main() {
	var a, b float64
	for {
		fmt.Print("Masukan berat belanjaan di kedua kantong: ")
		fmt.Scan(&a, &b)
		if a+b > 150 || a < 0 || b < 0 {
			break
		}
		selisih := a - b
		if selisih < 0 {
			selisih = -selisih
		}
		fmt.Println("Sepeda motor pak Andi akan oleng:", selisih >= 9)
	}
	fmt.Println("Proses selesai.")
}
