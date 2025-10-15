package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Now()

	res := twoSum([]int{3, 2, 4}, 6)

	elapsed := time.Since(start)
	fmt.Printf("Calculation took %s \n", elapsed)

	fmt.Println(res)
}
