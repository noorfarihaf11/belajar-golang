package main

import "fmt"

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

func main() {
    var nilString *string
    validString := "Hello World"

    var nilSlice []int
    validSlice := []int{1, 2, 3}

    var nilMap map[string]int
    validMap := map[string]int{"a": 1, "b": 2}

    var nilPerson *Person
    validPerson := &Person{Name: "Farah", Age: 20}

   fmt.Println("safeStringLength(nil):", safeStringLength(nilString))
	fmt.Println("safeStringLength(valid):", safeStringLength(&validString))

	fmt.Println("safeSliceLength(nil):", safeSliceLength(nilSlice))
	fmt.Println("safeSliceLength(valid):", safeSliceLength(validSlice))

	val, ok := safeMapAccess(nilMap, "a")
	fmt.Println("safeMapAccess(nil):", val, ok)
	val, ok = safeMapAccess(validMap, "a")
	fmt.Println("safeMapAccess(valid):", val, ok)

	fmt.Println("safePrintPerson(nil):", safePrintPerson(nilPerson))
	fmt.Println("safePrintPerson(valid):", safePrintPerson(validPerson))
}