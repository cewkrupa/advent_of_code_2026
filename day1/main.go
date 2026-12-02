package main

import (
	"bufio"
	"cewkrupa/aoc2026/util"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	util.Init(one, two)
}

func one(file *os.File) {
	ks := getSortedContainers(file)
	fmt.Println(ks[0] * ks[1] * ks[2])
}

func two(file *os.File) {
	ks := getSortedContainers(file)
	l := len(ks)
	fmt.Println(ks[l-1] * ks[l-2] * ks[l-3])
}

func getSortedContainers(file *os.File) []int {
	scanner := bufio.NewScanner(file)

	idMap := map[int]int{}

	// get the ints
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		// current val of this id in the map. if it's not there it's 0
		c := idMap[id]
		// then, add current val + 1
		idMap[id] = c + 1
	}

	// sort the keys of the map by their values
	ks := slices.SortedFunc(maps.Keys(idMap), func(a, b int) int {
		return cmp.Compare(idMap[b], idMap[a])
	})
	return ks
}
