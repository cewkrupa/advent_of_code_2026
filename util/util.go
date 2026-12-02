package util

import (
	"flag"
	"fmt"
	"os"
	"time"
)

/* Call Init to start the day.
 * This lets you do stuff like
 * `cd day1 && go run main.go --fileName=foo.txt --part=1`
 * fileName defaults to `./test_input.txt`.
 * part defaults to `0`.
 * Making some assumptions about the format of these puzzles, but that's fine right?
 *
 */
func Init(one func(inputFile *os.File), two func(inputFile *os.File)) {
	startTime := time.Now()

	var fileName string
	var part int
	flag.StringVar(&fileName, "fileName", "./test_input.txt", "name of input file")
	flag.IntVar(&part, "part", 0, "part of day")
	flag.Parse()

	fmt.Printf("input file: %v\n", fileName)

	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	switch part {
	case 1:
		fmt.Println("one")
		one(file)
	case 2:
		fmt.Println("two")
		two(file)
	default:
		one(file)
	}
	endTime := time.Now()
	fmt.Printf("completed in %v ms\n", endTime.Sub(startTime).Milliseconds())
}
