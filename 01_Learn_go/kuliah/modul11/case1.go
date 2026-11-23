package main
import "fmt"
func main() {
	var nama string
	fmt.Print("Masukkan nama tumbuhan: ")
	fmt.Scan(&nama)
	switch nama {
	case "kantong-semar", "utricularia":
		fmt.Println(nama, "adalah tumbuhan karnivora dan berasal dari indonesia")

	case "venus-flytrap", "cape-sundew":
		fmt.Println(nama, "adalah tumbuhan karnivora bukan asli indonesia")

	default:
		fmt.Println(nama, "bukan tumbuhan karnivora")
}
}