package main

import (
	"fmt"
	"math/rand"
	"slices"
)

type User struct {
	bal  int
	name string
}

func main() {
	arr := make([]int, 0)

	for i := 0; i < 22; i++ {
		arr = append(arr, i)
	}

	arr = append(arr, rand.Intn(100))
	arr = append(arr, -1)

	slices.SortFunc(arr, func(a, b int) int {
		if a < b {
			return 1
		}
		return -1
	})

	fmt.Println(arr)

}
