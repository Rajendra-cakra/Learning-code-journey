package main
import "fmt"
func main() {
	var b int
	fmt.Print("Bilangan: ")
	fmt.Scan(&b)
	fmt.Print("Faktor:")
	jumlah := 0
	for i := 1; i <= b; i++ {
		if b%i == 0 {
			fmt.Print(" ", i)
			jumlah++
		}
	}
	fmt.Println()
	fmt.Println("Prima:", jumlah == 2)
}