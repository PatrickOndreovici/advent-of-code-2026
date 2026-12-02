package main

import (
	"fmt"
	"os"
	"strings"
)

func part2() {
	path := "day02/input.txt"
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	program := strings.TrimSpace(string(dat))
	robotPath := "roygbv"

	counter := make(map[byte]int)

	for i := 0; i < len(program); i++ {
		counter[program[i]]++
	}

	currentIndex := 0
	total := 0

	for len(counter) > 0 {
		maxDistance := 0
		var bestColor byte

		for color, count := range counter {
			if count == 0 {
				continue
			}

			idx := strings.IndexByte(robotPath, color)
			distance := (idx - currentIndex + len(robotPath)) % len(robotPath)

			if distance == 0 {
				distance = len(robotPath)
			}

			if distance > maxDistance {
				maxDistance = distance
				bestColor = color
			}
		}

		total += maxDistance
		counter[bestColor]--

		if counter[bestColor] == 0 {
			delete(counter, bestColor)
		}

		currentIndex = strings.IndexByte(robotPath, bestColor)
	}

	fmt.Println(total)
}
