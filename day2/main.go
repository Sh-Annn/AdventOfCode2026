package main

import (
	"fmt"
	"log"
	"os"
)

var stepMap = map[rune]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func main() {
	current := stepMap['r']

	steps := ReadFile("input")
	//steps := "vvvvvv"

	stepTotal := CountSteps(steps, current)
	fmt.Println(stepTotal)
}

func CountSteps(steps string, current int) int {
	stepCount := 0
	for _, nextStep := range steps {
		next, ok := stepMap[nextStep]
		if !ok {
			fmt.Println("next cannot use:", next)
			continue
		}

		if next > current {
			// r o y g b v
			//   C   N
			stepCount += next - current
		} else {
			// r o y g b v
			// N       C
			stepCount += 6 - (current - next)
		}
		current = next
	}
	return stepCount
}

func ReadFile(filePath string) string {
	fileName := os.Args[1]

	// read file
	readBuf, err := os.ReadFile(fileName)
	if err != nil {
		log.Fatal(err)
	}

	return string(readBuf)
}
