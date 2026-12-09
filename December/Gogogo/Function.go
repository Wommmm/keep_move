package main

import "fmt"

func main() {
	done := make(chan int)

	close(done)

	v1, ok1 := <-done
	v2, ok2 := <-done

	fmt.Println(v1, ok1)
	fmt.Println(v2, ok2)
}

// func main() {
// 	c := make(chan string, 1)

// 	go func() {
// 		time.Sleep(5 * time.Second)
// 		c <- "任务完成"
// 	}()

// 	select {
// 	case result := <-c:
// 		fmt.Println(result)

// 	case <-time.After(3 * time.Second):
// 		fmt.Println("任务超时")
// 	}

// 	fmt.Println("程序结束")

// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	c1 := make(chan string)
// 	c2 := make(chan string)

// 	go func() {
// 		time.Sleep(5 * time.Second)
// 		c1 <- "服务器 A"
// 	}()

// 	go func() {
// 		time.Sleep(1 * time.Second)
// 		c2 <- "服务器 B"
// 	}()

// 	select {
// 	case v := <-c1:
// 		fmt.Println(v)

// 	case v := <-c2:
// 		fmt.Println(v)
// 	}
// }

// type rot13Reader struct {
// 	r io.Reader
// }

// func (rot rot13Reader) Read(p []byte) (int, error) {
// 	n, err := rot.r.Read(p)

// 	for i := 0; i < n; i++ {
// 		switch {
// 		case p[i] >= 'A' && p[i] <= 'Z':
// 			p[i] = (p[i]-'A'+13)%26 + 'A'
// 		case p[i] >= 'a' && p[i] <= 'z':
// 			p[i] = (p[i]-'a'+13)%26 + 'a'
// 		}
// 	}
// 	return n, err
// }

// func main() {
// 	s := strings.NewReader("Lbh penpxrq gur pbqr!")
// 	r := rot13Reader{s}

// 	io.Copy(os.Stdout, &r)
// }

// package main

// import (
// 	"fmt"
// 	"math"
// )

// type ErrNegativeSqrt float64

// func (e ErrNegativeSqrt) Error() string {
// 	return fmt.Sprintf("cannot Sqrt negative number: %v", float64(e))
// }

// func Sqrt(x float64) (float64, error) {
// 	if x < 0 {
// 		return 0, ErrNegativeSqrt(x)
// 	}
// 	return math.Sqrt(x), nil
// }

// func main() {
// 	fmt.Println(Sqrt(2))
// 	fmt.Println(Sqrt(-2))
// }

// type MyError struct {
// 	When time.Time
// 	What string
// }

// func (e *MyError) Error() string {
// 	return fmt.Sprintf("at %v, %s", e.When, e.What)
// }

// func run() error {
// 	return &MyError{
// 		time.Now(),
// 		"it didn't work",
// 	}
// }

// func main() {
// 	if err := run(); err != nil {
// 		fmt.Println(err)
// 	}
// }

// package main

// import "fmt"

// func main() {
// 	name := "Jack"
// 	age := 25

// 	s := fmt.Sprintf("%v is %v years old", name, age)

// 	fmt.Println(s)
// }

// package main

// import "fmt"

// type Person struct {
// 	Name string
// 	Age  int
// }

// func (p Person) String() string {
// 	return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
// }

// func main() {
// 	a := Person{"Arthur Dent", 42}
// 	z := Person{"Zaphod Beeblebrox", 9001}
// 	fmt.Println(a, z)
// }

// func main() {
// 	var i interface{} = "45"

// 	if n, ok := i.(int); ok {
// 		fmt.Println(n + 8)
// 	} else {
// 		fmt.Println("i is not an int")
// 	}
// }

// func main() {
// 	var i interface{}
// 	describe(i)

// 	i = 42
// 	describe(i)

// 	i = "hello"
// 	describe(i)
// }

// func describe(i interface{}) {
// 	fmt.Printf("(%v, %T)\n", i, i)
// }

// type I interface {
// 	M()
// }

// type T struct {
// 	S string
// }

// func (t *T) M() {
// 	if t == nil {
// 		fmt.Println("<nil>")
// 		return
// 	}
// 	fmt.Println(t.S)
// }

// func describe(i I) {
// 	fmt.Printf("(%v, %T)\n", i, i)
// }
// func main() {
// 	var i I

// 	var t *T
// 	i = t
// 	describe(i)
// 	i.M()

// 	i = &T{"Hello"}
// 	describe(i)
// 	i.M()
// }

// type I interface {
// 	M()
// }

// type T struct {
// 	S string
// }

// func (t *T) M() {
// 	fmt.Println(t.S)
// }

// type F float64

// func (f F) M() {
// 	fmt.Println(f)
// }

// func describe(i I) {
// 	fmt.Printf("(%v, %T)\n", i, i)
// }

// func main() {
// 	var i I
// 	i = &T{"Hello"}
// 	describe(i)
// 	i.M()

// 	i = F(math.Pi)
// 	describe(i)
// 	i.M()
// }

// type Abser interface {
// 	Abs() float64
// }

// func main() {
// 	var a Abser
// 	f := MyFloat(-math.Sqrt2)
// 	v := Vertex{3, 4}

// 	a = f
// 	a = &v

// 	fmt.Println(a.Abs())
// }

// type MyFloat float64

// func (f MyFloat) Abs() float64 {
// 	if f < 0 {
// 		return float64(-f)
// 	}
// 	return float64(f)
// }

// type Vertex struct {
// 	X, Y float64
// }

// func (v *Vertex) Abs() float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

// func main() {
// 	f := MyFloat(-3)
// 	fmt.Println(f.Abs1())
// 	a := Vertex{3, 4}
// 	a.Scale(10)
// 	fmt.Println(a.Abs())
// add := adder()

// fmt.Println(add(1))
// fmt.Println(add(2))
// fmt.Println(add(33))

// other := adder()
// fmt.Println(other(3))
// hypot := func(x, y float64) float64 {
// 	return math.Sqrt(x*x + y*y)
// }
// fmt.Println(hypot(5, 12))

// fmt.Println(compute(hypot))
// fmt.Println(compute(math.Pow))
// func (f MyFloat) Abs1() float64 {
// 	if f < 0 {
// 		return float64(-f)
// 	}
// 	return float64(f)
// }

// func compute(fn func(float64, float64) float64) float64 {
// 	return fn(3, 4)
// }

// func adder() func(int) int {
// 	sum := 0

// 	return func(x int) int {
// 		sum += x
// 		return sum
// 	}
// }

// type Vertex struct {
// 	X, Y float64
// }

// func (v Vertex) Abs() float64 {
// 	return math.Sqrt(v.X*v.X + v.Y*v.Y)
// }

// func (v *Vertex) Scale(f float64) {
// 	v.X = v.X * f
// 	v.Y = v.Y * f

// }
