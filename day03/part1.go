package main

import (
	"bytes"
	"fmt"
	"os"
)

func part1() {
	path := "day03/input.txt"
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	matrix := bytes.Split(dat, []byte{'\n'})
	counter := 0
	for i := 0; i < len(matrix); i++ {
		for j := 0; j < len(matrix[i]); j++ {
			if matrix[i][j] == '#' {
				for k := 1; i+k < len(matrix) && j+k < len(matrix[i]); k++ {
					if matrix[i+k][j+k] == '#' && matrix[i+k][j] == '#' && matrix[i][j+k] == '#' {
						counter++
					}
				}
			}
		}
	}
	fmt.Println(counter)
}
