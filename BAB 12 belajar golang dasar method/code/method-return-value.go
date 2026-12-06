package main
import "fmt"

type Tanaman struct {
	Nama           string
	Tinggi         int
	Pertumbuhan    int
}

func (t Tanaman) TinggiSetelahSebulan() int {
	return t.Tinggi + t.Pertumbuhan
}

func main() {
	pohon := Tanaman{
		Nama:        "mangga",
		Tinggi:      40,
		Pertumbuhan: 8,
	}

	hasil := pohon.TinggiSetelahSebulan()

	fmt.Println("Nama tanaman:", pohon.Nama)
	fmt.Println("Tinggi sekarang:", pohon.Tinggi, "cm")
	fmt.Println("Pertumbuhan per bulan:", pohon.Pertumbuhan, "cm")
	fmt.Println("Tinggi setelah sebulan:", hasil, "cm")
}