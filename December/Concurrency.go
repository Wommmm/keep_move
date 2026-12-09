package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu sync.RWMutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	c.v[key]++
}

func main() {
	c := SafeCounter{
		v: make(map[string]int),
	}

	done := make(chan bool)

	for i := 0; i < 1000; i++ {
		go func() {
			c.Inc("foo")
			done <- true
		}()
	}

	for i := 0; i < 1000; i++ {
		<-done
	}

	fmt.Println(c.v["foo"])
}

// package main

// import (
// 	"fmt"
// 	"sync"
// )

// type SafeCounter struct {
//     mu sync.RWMutex
//     v  map[string]int
// }

// func (c *SafeCounter) Inc(key string) {
//     c.mu.Lock()
//     defer c.mu.Unlock()

//     c.v[key]++
// }

// func (c *SafeCounter) Value(key string) int {
//     c.mu.RLock()
//     defer c.mu.RUnlock()

//     return c.v[key]
// }

// func main() {
//     c := SafeCounter{
//         v: make(map[string]int),
//     }

//     c.Inc("foo")
//     c.Inc("foo")

//     fmt.Println(c.Value("foo"))
// }

// func Walk(s []int, ch chan int, done chan int) {
// 	defer close(ch)

// 	for _, v := range s {
// 		select {
// 		case ch <- v:

// 		case <-done:
// 			return
// 		}
// 	}
// }

// func Same(s1, s2 []int) bool {
// 	ch1 := make(chan int)
// 	ch2 := make(chan int)
// 	done := make(chan int)

// 	defer close(done)

// 	go Walk(s1, ch1, done)
// 	go Walk(s2, ch2, done)

// 	for i := 0; i < 3; i++ {
// 		v1 := <-ch1
// 		v2 := <-ch2

// 		if v1 != v2 {
// 			return false
// 		}
// 	}

// 	return true
// }

// func main() {
// 	s1 := []int{1, 2, 3}
// 	s2 := []int{1, 4, 3}

// 	fmt.Println(Same(s1, s2))
// }

// package main

// import (
//     "fmt"
//     "time"
// )

// func task(c chan int) {
//     fmt.Println("准备发送")

//     c <- 100

//     fmt.Println("发送完成")
// }

// func main() {
//     c := make(chan int)

//     go task(c)

//     time.Sleep(3 * time.Second)

//     n := <-c

//     fmt.Println(n)

//     time.Sleep(time.Second)
// }
// func task(c chan int) {
// 	time.Sleep(2 * time.Second)
// 	c <- 100
// }

// func main() {
// 	c := make(chan int)

// 	go task(c)
// 	fmt.Println("sleeping......")

// 	n := <-c
// 	fmt.Println(n)
// 	fmt.Println("over")
// }

// func task() {
// 	time.Sleep(2 * time.Second)
// 	fmt.Println("ok")
// }

// func say(s string) {
// 	for i := 0; i < 5; i++ {
// 		time.Sleep(100 * time.Millisecond)
// 		fmt.Println(s)
// 	}
// }
// func main() {
// 	go task()
// 	fmt.Println("next")
// 	time.Sleep(3 * time.Second)
// }

// type Box[T any] struct {
// 	Value T
// }

// func (b Box[T]) Get() T {
// 	return b.Value
// }
// func main() {
// 	a := Box[int]{Value: 100}
// 	b := Box[string]{Value: "hello"}

// 	fmt.Println(a.Get())
// 	fmt.Println(b.Get())
// }

// func Index[T comparable](s []T, x T) int {
// 	for i, v := range s {
// 		if v == x {
// 			return i
// 		}
// 	}
// 	return -1
// }

// func main() {
// 	si := []int{10, 20, 15, -10}
// 	fmt.Println(Index(si, 15))

// 	ss := []string{"foo", "bar", "baz"}
// 	fmt.Println(Index(ss, "bar"))
// }

// func Equal[T comparable](a, b T) bool {
// 	return a == b
// }

// func Identity[T any](v T) T {
// 	return v
// }
// func main() {
// 	n := Identity(10)
// 	fmt.Println(n)
// }

// func main() {
// 	fmt.Println(Equal(10, 20))
// 	fmt.Println(Equal("hello", "hello"))
// 	fmt.Println(Equal(true, false))
// }
