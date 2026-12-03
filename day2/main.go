package main

import (
	"bufio"
	"cewkrupa/aoc2026/util"
	"fmt"
	"os"
)

func main() {
	util.Init(one, two)
}

func one(file *os.File) {
	fmt.Println("ONE")
	scanner := bufio.NewScanner(file)

	// eh we just need the one line
	scanner.Scan()
	program := scanner.Text()

	instrmap := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	offset := 1
	cycle := 0

	for _, instr := range program {
		i := instrmap[instr]
		if i > offset {
			offset = i
		} else if i <= offset {
			cycle++
			offset = i
		}
	}

	// don't count the starting offset
	count := cycle*len(instrmap) + offset - 1

	fmt.Println(count)

}

func two(file *os.File) {
	fmt.Println("TWO")
}
