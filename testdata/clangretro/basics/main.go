// Command basics checks the basic language features: maps, interfaces,
// generics, slices, strings and floating point.
package main

import (
	"fmt"
	"sort"
	"strings"
)

type shape interface {
	area() float64
	name() string
}

type rect struct{ w, h float64 }
type circle struct{ r float64 }

func (r rect) area() float64   { return r.w * r.h }
func (r rect) name() string    { return "rect" }
func (c circle) area() float64 { return 3.14159 * c.r * c.r }
func (c circle) name() string  { return "circle" }

// sum adds the values of a slice of any number type.
func sum[T int | float64](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}

func main() {
	fmt.Println("Hello from TinyGo on clang-retro")
	counts := map[string]int{}
	for _, w := range strings.Fields("the quick brown fox jumps over the lazy dog the end") {
		counts[w]++
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s=%d ", k, counts[k])
	}
	fmt.Println()
	shapes := []shape{rect{3, 4}, circle{2}}
	for _, s := range shapes {
		fmt.Printf("%s %.3f\n", s.name(), s.area())
	}
	fmt.Println("sum int:", sum([]int{1, 2, 3, 4}), "sum float:", sum([]float64{0.5, 0.25}))
	fmt.Println("done")
}
