package main
import "fmt"

func main() {
	angka := []int{20, 30, 40}
	slice := angka[1:3]
	fmt.Println("Slice:", slice)
	fmt.Println("Panjang:", len(slice))
}