package main
import "fmt"
func main() {
	var n int
	fmt.Scan(&n)

	jumlah := 0
	for {
		jumlah++
		n = n / 10
		if n == 0 {
			break
		}
	}
	fmt.Println(jumlah)
}