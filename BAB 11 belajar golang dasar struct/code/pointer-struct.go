package main
import "fmt"

type Taruni struct {
	Nama   string
	Tingkat int
}

func naikTingkat(taruni *Taruni) {
	taruni.Tingkat++
}

func main() {
	taruni := Taruni{
		Nama: "Keyla Caesar",
		Tingkat: 2,
	}

	fmt.Println("Sebelum Kenaikan Tingkat")
	fmt.Println("Nama:", taruni.Nama)
	fmt.Println("Tingkat:", taruni.Tingkat)

	naikTingkat(&taruni)

	fmt.Println()
	fmt.Println("Setelah Kenaikan Tingkat")
	fmt.Println("Nama:", taruni.Nama)
	fmt.Println("Tingkat:", taruni.Tingkat)
}