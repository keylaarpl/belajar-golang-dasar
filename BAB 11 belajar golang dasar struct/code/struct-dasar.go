package main
import "fmt"

type Taruni struct {
	Nama    string
	Umur    int
	Jurusan string
	Tingkat int
	Aktif bool
}

func main() {
	taruni := Taruni{
		Nama:    "Keyla Caesar",
		Umur:    18,
		Jurusan: "Rekayasa Perangkat Lunak",
		Tingkat: 3,
		Aktif: true,
	}

	fmt.Println("Data Taruni")
	fmt.Println("Nama:", taruni.Nama)
	fmt.Println("Umur:", taruni.Umur)
	fmt.Println("Jurusan:", taruni.Jurusan)
	fmt.Println("Tingkat:", taruni.Tingkat)
	fmt.Println("Aktif:", taruni.Aktif)
}