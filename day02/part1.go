package main

import (
	"fmt"
	"os"
	"strings"
)

func part1() {
	path := "day02/input.txt"
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	program := string(dat)
	robotPath := "roygbv"
	currentIndex := 0
	total := 0
	for i := 0; i < len(program); i++ {
		nextIndex := strings.Index(robotPath, string(program[i]))
		if nextIndex > currentIndex {
			total += (nextIndex - currentIndex)
		} else {
			total += (len(robotPath) - currentIndex + nextIndex)
		}
		currentIndex = nextIndex
	}
	fmt.Println(total)
}
