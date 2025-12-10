package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, err := readInputData("./input.txt")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Start Input (small slice): %v\n", input[0:30])

	output, err := getActualPassword(input[:len(input)-1])
	// output, err := getActualPassword(input[0:20])
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Answer: %v\n", output)
}

func readInputData(filepath string) ([]string, error) {
	rawText, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	rawString := string(rawText)
	return strings.Split(rawString, "\n"), nil
}

func getActualPassword(input []string) (int, error) {
	zeros := 0

	current := 50
	for _, value := range input {
		direction := value[0]
		distance, err := strconv.Atoi(value[1:])
		if err != nil {
			return 0, err
		}

		if direction == 'L' {
			current -= distance
		}
		if direction == 'R' {
			current += distance
		}

		if current > 100 {
			current -= 100
		}

		if current < 0 {
			current += 100
		}

		if current == 0 {
			zeros++
		}
		fmt.Printf("Direction: %v\nDistance: %v\nCurrent: %v\n", string(direction), distance, current)
	}

	return zeros, nil
}
