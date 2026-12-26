// Command runtime checks the garbage collector, goroutines, channels,
// time.Sleep and recover.
package main

import (
	"fmt"
	"runtime"
	"time"
)

type node struct {
	next *node
	data [16]int
}

// churn allocates many short-lived lists, so that the garbage collector must
// run many times. It returns a checksum of the last list.
func churn() int {
	var keep *node
	for i := 0; i < 5000; i++ {
		var head *node
		for j := 0; j < 20; j++ {
			head = &node{next: head}
			head.data[0] = j
		}
		keep = head
	}
	total := 0
	for n := keep; n != nil; n = n.next {
		total += n.data[0]
	}
	return total
}

// mayPanic panics when n is odd, and recovers the panic value.
func mayPanic(n int) (result string) {
	defer func() {
		if r := recover(); r != nil {
			result = fmt.Sprint("recovered: ", r)
		}
	}()
	if n%2 == 1 {
		panic(fmt.Sprintf("odd %d", n))
	}
	return "no panic"
}

func main() {
	fmt.Println("checksum:", churn())
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	fmt.Println("gc cycles > 0:", ms.NumGC > 0)

	results := make(chan int)
	for i := 1; i <= 4; i++ {
		go func(id int) {
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
			results <- id * id
		}(i)
	}
	total := 0
	for i := 0; i < 4; i++ {
		total += <-results
	}
	fmt.Println("goroutines:", total)

	fmt.Println(mayPanic(2))
	fmt.Println(mayPanic(3))
	start := time.Now()
	time.Sleep(50 * time.Millisecond)
	fmt.Println("slept >= 50ms:", time.Since(start) >= 50*time.Millisecond)
	fmt.Println("done")
}
