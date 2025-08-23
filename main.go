package main

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Struct
type Person struct {
	Name string
	Age  int
}

func safeStringLength(s *string) int {
	if s == nil {
		return 0
	}
	return len(*s)
}

func safeSliceLength(slice []int) int {
	if slice == nil {
		return 0
	}
	return len(slice)
}

func safeMapAccess(m map[string]int, key string) (int, bool) {
	if m == nil {
		return 0, false
	}
	val, ok := m[key]
	return val, ok
}

func safePrintPerson(p *Person) string {
	if p == nil {
		return "Person is nil"
	}
	return fmt.Sprintf("Person: %s (%d tahun)", p.Name, p.Age)
}

func swap(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		var output []string

		nama := "Noor Fariha"
		umur := 20
		tinggi := 160.5
		menikah := false
		hobi := []string{"membaca", "coding", "jalan-jalan"}

		output = append(output, fmt.Sprintf("Nama: %s", nama))
		output = append(output, fmt.Sprintf("Umur: %d", umur))
		output = append(output, fmt.Sprintf("Tinggi: %.1f", tinggi))
		output = append(output, fmt.Sprintf("Menikah: %v", menikah))
		output = append(output, fmt.Sprintf("Hobi: %v", hobi))

		mahasiswa := map[string]int{
			"Daffa":    90,
			"Adrian":   85,
			"Ramadhan": 78,
		}
		for n, nilai := range mahasiswa {
			output = append(output, fmt.Sprintf("Nama: %s | Nilai: %d", n, nilai))
		}
		output = append(output, fmt.Sprintf("Nilai Adrian: %d", mahasiswa["Adrian"]))

		x, y := 10, 20
		output = append(output, fmt.Sprintf("Sebelum swap: x=%d, y=%d", x, y))
		swap(&x, &y)
		output = append(output, fmt.Sprintf("Sesudah swap: x=%d, y=%d", x, y))

		var nilString *string
		validString := "Hello World"

		var nilSlice []int
		validSlice := []int{1, 2, 3}

		var nilMap map[string]int
		validMap := map[string]int{"a": 1, "b": 2}

		var nilPerson *Person
		validPerson := &Person{Name: "Farah", Age: 20}

		output = append(output, fmt.Sprintf("safeStringLength(nil): %d", safeStringLength(nilString)))
		output = append(output, fmt.Sprintf("safeStringLength(valid): %d", safeStringLength(&validString)))

		output = append(output, fmt.Sprintf("safeSliceLength(nil): %d", safeSliceLength(nilSlice)))
		output = append(output, fmt.Sprintf("safeSliceLength(valid): %d", safeSliceLength(validSlice)))

		val, ok := safeMapAccess(nilMap, "a")
		output = append(output, fmt.Sprintf("safeMapAccess(nil): %d, %v", val, ok))
		val, ok = safeMapAccess(validMap, "a")
		output = append(output, fmt.Sprintf("safeMapAccess(valid): %d, %v", val, ok))

		output = append(output, fmt.Sprintf("safePrintPerson(nil): %s", safePrintPerson(nilPerson)))
		output = append(output, fmt.Sprintf("safePrintPerson(valid): %s", safePrintPerson(validPerson)))

		html := fmt.Sprintf("<html><body><pre>%s</pre></body></html>", strings.Join(output, "\n"))
		return c.Type("html").SendString(html)
	})

	app.Listen(":3000")
}
