package main
import "fmt"

type Identitas struct {
	Nama string
	Umur int
}

type Pendidikan struct {
	Jurusan string
	Sekolah string
}

type Taruni struct {
	Identitas  Identitas
	Pendidikan Pendidikan
	Tingkat    int
}

func main() {
	taruni := Taruni{
		Identitas: Identitas{
			Nama: "Keyla",
			Umur: 18,
		},
		Pendidikan: Pendidikan{
			Jurusan: "Rekayasa Perangkat Lunak",
			Sekolah: "SMKN 2 Subang",
		},
		Tingkat: 3,
	}

	fmt.Println("Data Lengkap Taruni")
	fmt.Println("Nama:", taruni.Identitas.Nama)
	fmt.Println("Umur:", taruni.Identitas.Umur)
	fmt.Println("Sekolah:", taruni.Pendidikan.Sekolah)
	fmt.Println("Jurusan:", taruni.Pendidikan.Jurusan)
	fmt.Println("Tingkat:", taruni.Tingkat)
}