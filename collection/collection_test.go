package collection

import (
	"fmt"
	"math/rand"
	"testing"
)

func TestSort(t *testing.T) {
	s := initIntSlice()
	sortedS := Sort(s)
	printSlice(sortedS)

}
func TestDedup(t *testing.T) {
	s := initIntSlice()
	fmt.Println("pre-dedup")
	printSlice(s)

	fmt.Println("post-dedup")
	dedupedS := Dedup(s)
	printSlice(dedupedS)
}
func TestGroupBy(t *testing.T) {
	s := initIntSlice()
	fmt.Println("pre-gb")
	printSlice(s)

	fmt.Println("post-gb")
	gbS := GroupBy(s, func(i int) string {
		if i%2 == 0 {
			return "odd"
		}
		return "even"
	})
	for k, v := range gbS {
		fmt.Println("key: ", k)
		printSlice(v)
	}
}
func initIntSlice() []int {
	maxLen := 32
	s := make([]int, 0, maxLen)
	for i := 0; i < maxLen; i++ {
		s = append(s, rand.Intn(16))
	}
	return s
}
func printSlice[T any](s []T) {
	for _, v := range s {
		fmt.Printf("%v\t", v)
	}
	fmt.Println()
}
