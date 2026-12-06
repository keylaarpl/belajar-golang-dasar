package main

import "fmt"

func main() {
	const status = "Single"

	switch status {
	case "punya pacar":
		fmt.Println("Selamat ya")
	case "Single":
		fmt.Println("Mau Juga Single Punya Pacar ....")
	default:
		fmt.Println("Status tidak diketahui")
	}
}