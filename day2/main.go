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

	instrbuckets := map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}

	for _, instr := range program {
		instrbuckets[instr]++
	}

	offset := 1
	cycle := 0

	// go over the buckets in nearly-reverse order, since
	// the previous one will always be greatest distance
	// but you still have to start at r.
	for _, k := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		bucket := instrbuckets[k]

		for _ = range bucket {
			i := instrmap[k]
			if i > offset {
				offset = i
			} else if i <= offset {
				cycle++
				offset = i
			}
		}
	}

	// don't count the starting offset
	count := cycle*len(instrmap) + offset - 1

	fmt.Println(count)
}
