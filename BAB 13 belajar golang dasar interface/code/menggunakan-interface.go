package main

import "fmt"

type AlatMusik interface {
	Mainkan()
}

type Piano struct {
	Merek string
}

type Biola struct {
	JenisSenar int
}

func (p Piano) Mainkan() {
	fmt.Println("Memainkan piano merek", p.Merek)
}

func (b Biola) Mainkan() {
	fmt.Println("Memainkan biola dengan", b.JenisSenar, "senar.")
}

func TampilkanMusik(alat AlatMusik) {
	alat.Mainkan()
}

func main() {
	pianoDigital := Piano{
		Merek: "Casio",
	}

	biolaKlasik := Biola{
		JenisSenar: 4,
	}

	TampilkanMusik(pianoDigital)
	TampilkanMusik(biolaKlasik)
}