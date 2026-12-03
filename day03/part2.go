package main

import (
	"bytes"
	"fmt"
	"os"
)

func part2() {
	path := "day03/input.txt"
	dat, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	matrix := bytes.Split(bytes.TrimSpace(dat), []byte{'\n'})
	rows := len(matrix)
	cols := len(matrix[0])
	counter := 0

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if matrix[i][j] != '#' {
				continue
			}

			for i2 := i; i2 < rows; i2++ {
				for j2 := j + 1; j2 < cols; j2++ {
					if matrix[i2][j2] != '#' {
						continue
					}

					di := i2 - i
					dj := j2 - j

					i3 := i2 + dj
					j3 := j2 - di
					i4 := i + dj
					j4 := j - di

					if i3 < rows && j4 >= 0 && matrix[i3][j3] == '#' && matrix[i4][j4] == '#' {
						counter++
					}
				}
			}
		}
	}

	fmt.Println(counter)
}
