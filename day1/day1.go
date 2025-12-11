package day1

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

type dial struct {
	Position int
	Min      int
	Max      int
}

func (d *dial) TurnRight(steps int) {
	d.Position = (d.Position + steps) % (d.Max + 1)
	if d.Position < d.Min {
		d.Position += (d.Max + 1)
	}
}

func (d *dial) TurnLeft(steps int) {
	d.Position = (d.Position - steps) % (d.Max + 1)
	if d.Position < d.Min {
		d.Position += (d.Max + 1)
	}
}

func CreateDial() *dial {
	return &dial{
		Position: 50,
		Min:      0,
		Max:      99,
	}
}

func Run() {
	fmt.Println("Day 1:")
	fmt.Println("Part 1:")
	part1("day1_input.txt")
	fmt.Println("Part 2:")
	part2()
}

func part1(inputFile string) {

	// Read the input file
	filePath := filepath.Join("day1", inputFile)
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	dial := CreateDial()
	scanner := bufio.NewScanner(file)
	count_times_at_0 := 0

	// Process each line
	for scanner.Scan() {
		instruction := scanner.Text()
		if len(instruction) < 2 {
			continue
		}

		direction := instruction[0]
		steps := 0

		// Parse the number after the direction
		fmt.Sscanf(instruction[1:], "%d", &steps)

		if direction == 'L' {
			dial.TurnLeft(steps)
		} else if direction == 'R' {
			dial.TurnRight(steps)
		}

		if dial.Position == 0 {
			count_times_at_0++
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	fmt.Printf("Final position: %d\n", dial.Position)
	fmt.Printf("Times at position 0: %d\n", count_times_at_0)
}

func part2() {
}
