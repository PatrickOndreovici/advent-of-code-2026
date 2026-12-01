package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func part1() {
	path := "day01/input.txt"
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	numbers := strings.Split(string(dat), "\n")

	counterMap := make(map[int]int)

	for i := 0; i < len(numbers); i++ {
		n, err := strconv.Atoi(numbers[i])
		if err != nil {
			panic(err)
		}
		counterMap[n]++
	}

	largest := []int{}

	for n, _ := range counterMap {
		largest = append(largest, n)
	}

	sort.Slice(largest, func(i, j int) bool {
		return counterMap[largest[i]] > counterMap[largest[j]]
	})

	product := 1
	for i := range 3 {
		fmt.Println(largest[i])
		product *= largest[i]
	}

	fmt.Println(product)

}
