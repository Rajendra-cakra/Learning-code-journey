package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64
	fmt.Scan(&x)

	target := math.Ceil(x)
	for x < target {
		x = math.Round((x+0.1)*10) / 10
		fmt.Println(x)
	}
}