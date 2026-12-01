package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("--- Part 1 ---")
	start := time.Now()
	part1()
	fmt.Printf("⏱️  %s\n\n", time.Since(start))

	fmt.Println("--- Part 2 ---")
	start = time.Now()
	part2()
	fmt.Printf("⏱️  %s\n", time.Since(start))
}
