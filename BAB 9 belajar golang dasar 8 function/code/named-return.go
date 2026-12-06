package main
import "fmt"

func luasPersegi(panjang, lebar int) (luas int) {
    luas = panjang * lebar
    return
}

func main() {
    fmt.Println("Luas:", luasPersegi(6, 5))
}