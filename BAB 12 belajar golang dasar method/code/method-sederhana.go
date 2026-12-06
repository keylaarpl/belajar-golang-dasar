package main
import "fmt"

type Kelinci struct {
	Nama  string
	Warna string
	Umur  int
}

func (k Kelinci) Perkenalan() {
	fmt.Printf("Halo, nama kelinci ini %s.\n", k.Nama)
	fmt.Printf("Warnanya %s dan berumur %d tahun.\n", k.Warna, k.Umur)
}

func main() {
	hewan := Kelinci{
		Nama:  "Cimi",
		Warna: "Putih",
		Umur:  1,
	}

	hewan.Perkenalan()
}