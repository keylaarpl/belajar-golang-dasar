package main
import "fmt"

type Kendaraan struct {
	Merek string
	Warna string
}

func (k Kendaraan) UbahWarna(warnaBaru string) {
	k.Warna = warnaBaru

	fmt.Println("Warna di dalam method:", k.Warna)
}

func main() {
	motor := Kendaraan{
		Merek: "Aerox",
		Warna: "Biru",
	}

	fmt.Println("Sebelum method dipanggil:", motor.Warna)

	motor.UbahWarna("Merah")

	fmt.Println("Setelah method dipanggil:", motor.Warna)
}