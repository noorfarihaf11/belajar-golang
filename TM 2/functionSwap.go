package main

import "fmt"

func swap(a, b *int) {
    *a, *b = *b, *a
}

func main() {
    x, y := 10, 20
    fmt.Println("Sebelum swap: x =", x, "y =", y)
    swap(&x, &y)
    fmt.Println("Sesudah swap: x =", x, "y =", y)
}
