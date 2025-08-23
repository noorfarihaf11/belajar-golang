package main

import "fmt"

func main() {
    mahasiswa := map[string]int{
        "Daffa":  90,
        "Adrian": 85,
        "Ramadhan": 78,
    }

   for nama, nilai := range mahasiswa {
    fmt.Println("Nama:", nama, "| Nilai:", nilai)
	}
	
    fmt.Println("Nilai Adrian:", mahasiswa["Adrian"])
}
