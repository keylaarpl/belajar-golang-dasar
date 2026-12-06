package main
import "fmt"

type BisaTerbang interface {
	Terbang()
}

type Burung struct {
	Jenis string
}

type Drone struct {
	Model string
}

func (b Burung) Terbang() {
	fmt.Println(b.Jenis, "terbang menggunakan sayap.")
}

func (d Drone) Terbang() {
	fmt.Println("Drone", d.Model, "terbang menggunakan remote/gps.")
}

func main() {
	Kakatua := Burung{
		Jenis: "Kakatua",
	}

	drone := Drone{
		Model: "DJI Mavic",
	}

	var objek1 BisaTerbang = Kakatua
	var objek2 BisaTerbang = drone

	objek1.Terbang()
	objek2.Terbang()
}