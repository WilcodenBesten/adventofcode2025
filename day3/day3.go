package day3

import (
	"fmt"
	"os"
)

type battery struct {
	Joltages []int
}

func CreateBattery(joltages string) *battery {
	// Each character represents a joltage
	joltageValues := []int{}
	for _, ch := range joltages {
		joltageValues = append(joltageValues, int(ch-'0'))
	}
	return &battery{
		Joltages: joltageValues,
	}
}

func GetHighestJoltage(b *battery) int {
	// Try all possible pairs of batteries (i, j) where i < j
	// The joltage produced is battery[i]*10 + battery[j]
	// Find the maximum joltage possible
	maxJoltage := 0

	for i := 0; i < len(b.Joltages)-1; i++ {
		for j := i + 1; j < len(b.Joltages); j++ {
			joltage := b.Joltages[i]*10 + b.Joltages[j]
			if joltage > maxJoltage {
				maxJoltage = joltage
			}
		}
	}

	return maxJoltage
}

func Run() {
	fmt.Println("Day 3:")

	part1("day3_input.txt")
}

func part1(inputFile string) {
	// Read the input file that contains battery joltage strings, one per line
	file, err := os.Open("day3/" + inputFile)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	sum_of_all_joltages := 0

	var line string
	for {
		_, err := fmt.Fscanf(file, "%s\n", &line)
		if err != nil {
			break
		}

		battery := CreateBattery(line)
		sum_of_all_joltages += GetHighestJoltage(battery)
	}
	fmt.Printf("Sum of all highest joltages: %d\n", sum_of_all_joltages)
}
