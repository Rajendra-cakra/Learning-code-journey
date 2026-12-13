package main

import "fmt"

func main() {
	var K int
	fmt.Print("Nilai K = ")
	fmt.Scan(&K)
	hasil := 1.0
	for k := 0; k <= K; k++ {
		x := float64(k)
		hasil *= (4*x + 2) * (4*x + 2) / ((4*x + 1) * (4*x + 3))
	}
	fmt.Printf("Nilai akar 2 = %.10f\n", hasil)
}
