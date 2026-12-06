package main
import "fmt"

func main() {
	nilai := map[string]int{
    "Keyla": 99,
    "Mutia": 75,
	}

	fmt.Println("Nilai Keyla:", nilai["Keyla"])
	fmt.Println("Nilai Mutia:", nilai["Mutia"])
}