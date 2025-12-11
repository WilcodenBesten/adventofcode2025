package day1

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
)

type dial struct {
	Position           int
	Min                int
	Max                int
	PositionZeroPassed int // Part two: whenever a turn crosses position 0, increment this counter
}

func (d *dial) TurnRight(steps int) {
	oldPosition := d.Position

	// Count how many times we land on position 0 during this turn
	if oldPosition+steps >= d.Max+1 {
		d.PositionZeroPassed += (oldPosition + steps) / (d.Max + 1)
	}

	// Calculate final position
	d.Position = (oldPosition + steps) % (d.Max + 1)
}

func (d *dial) TurnLeft(steps int) {
	oldPosition := d.Position

	// Count how many times we land on position 0 during this turn
	if oldPosition > 0 {
		// Not starting at 0
		if steps >= oldPosition {
			// We will reach 0
			remaining := steps - oldPosition
			d.PositionZeroPassed += (remaining / (d.Max + 1)) + 1
		}
	} else {
		// Starting at 0
		if steps > d.Max {
			// We wrap around and hit 0 again
			d.PositionZeroPassed += (steps / (d.Max + 1))
		}
	}

	// Calculate final position
	d.Position = (oldPosition - steps) % (d.Max + 1)
	if d.Position < d.Min {
		d.Position += (d.Max + 1)
	}
}

func CreateDial() *dial {
	return &dial{
		Position:           50,
		Min:                0,
		Max:                99,
		PositionZeroPassed: 0,
	}
}

func Run() {
	fmt.Println("Day 1:")
	part1("day1_input.txt")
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

	fmt.Println("Part 1:")
	fmt.Printf("Final position: %d\n", dial.Position)
	fmt.Printf("Times at position 0: %d\n", count_times_at_0)

	fmt.Println("Part 2:")
	fmt.Printf("Total times dial pointed at 0: %d\n", dial.PositionZeroPassed)
}
