package main

import "fmt"

type Person2 struct {
	Name string
	Age  int
}

func (p Person2) String() string {
	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

// func main() {
// 	var i interface{} = 42

// 	switch v := i.(type) {
// 	case int:
// 		fmt.Println(v * 2)
// 	case float64:
// 		fmt.Println(v * 2)
// 	default:
// 		fmt.Println("其他类型")
// 	}
// }

// func WordCount(s string) map[string]int {
// 	counts := make(map[string]int)

// 	for _, word := range strings.Fields(s) {
// 		counts[word]++
// 	}

// 	return counts
// }

// func main() {
// 	wc.Test(WordCount)
// }

// func main() {
// 	m := make(map[string]int)

// 	m["Answer"] = 42
// 	fmt.Println(m["Answer"])

// 	m["Answer"] = 48
// 	fmt.Println(m["Answer"])

// 	delete(m, "Answer")
// 	fmt.Println(m["Answer"])

// 	v, ok := m["Answer"]
// 	fmt.Println("The value:", v, "Present?", ok)
// }

// func printSlice(s []int) {
// 	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
// }
// func main() {
// 	var s []int
// 	printSlice(s)

// 	s = append(s, 0)
// 	printSlice(s)

// 	s = append(s, 1)
// 	printSlice(s)

// 	s = append(s, 2, 3, 4)
// 	printSlice(s)
// }

// func main() {
// 	Stringg()

// }

// func Stringg() {
// 	var a [2]string
// 	a[0] = "Hello"
// 	a[1] = "World"
// 	fmt.Println(a[0], a[1])
// 	fmt.Println(a)

// 	primes := [6]int{2, 3, 5, 7, 11, 13}
// 	fmt.Println(primes)
// }

// func main() {
// 	primes := [6]int{2, 3, 5, 7, 11, 13}

// 	var s []int = primes[1:4]
// 	fmt.Println(s)
// }

// func main() {
// 	names := [4]string{
// 		"John",
// 		"Paul",
// 		"George",
// 		"Ringo",
// 	}
// 	fmt.Println(names)

// 	a := names[0:2]
// 	b := names[1:3]
// 	fmt.Println(a, b)

// 	b[0] = "XXX"
// 	fmt.Println(a, b)
// 	fmt.Println(names)

// }

// func main() {
// 	q := []int{2, 3, 5, 7, 11, 13}
// 	fmt.Println(q)

// 	r := []bool{true, false, true, true, false, true}
// 	fmt.Println(r)

// 	s := []struct {
// 		i int
// 		b bool
// 	}{
// 		{2, true},
// 		{3, false},
// 		{5, true},
// 		{7, true},
// 		{11, false},
// 		{13, true},
// 	}
// 	fmt.Println(s)
// }
