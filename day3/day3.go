package day3

import (
	"fmt"
	"math"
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

func GetHighestJoltage(b *battery, num_of_batteries int) int {
	numberOfJoltages := len(b.Joltages)

	// For 2 batteries, we can check all pairs efficiently with a simple nested loop
	if num_of_batteries == 2 {
		maxJoltage := 0
		// Try every combination of two batteries (i, j) where i comes before j
		for i := 0; i < numberOfJoltages-1; i++ {
			for j := i + 1; j < numberOfJoltages; j++ {
				// Combine them as a 2-digit number: battery[i] is tens place, battery[j] is ones place
				joltage := b.Joltages[i]*10 + b.Joltages[j]
				if joltage > maxJoltage {
					maxJoltage = joltage
				}
			}
		}
		return maxJoltage
	}

	// For larger numbers of batteries (e.g., 12), checking all combinations would take too long
	// Instead, we use a GREEDY ALGORITHM:
	// Build the result left-to-right, always picking the largest available digit at each position
	// while ensuring we leave enough remaining digits for future positions
	//
	// Example: To pick 3 batteries from "52341"
	// Position 1: Can search indices 0-2 (must leave 2 digits after for positions 2&3)
	//             Find max in [5,2,3] = 5 at index 0. Select it.
	// Position 2: Can search indices 1-3 (must leave 1 digit after for position 3)
	//             Find max in [2,3,4] = 4 at index 3. Select it.
	// Position 3: Must use index 4 (last remaining digit)
	//             Select 1 at index 4.
	// Result: 541

	selected := make([]int, 0, num_of_batteries)
	startPos := 0 // The earliest position we can search from (moves forward as we select digits)

	for len(selected) < num_of_batteries {
		// Calculate how many more batteries we need AFTER this one
		remainingNeeded := num_of_batteries - len(selected) - 1

		// Calculate the latest position we can search up to
		// We need to leave 'remainingNeeded' digits after our selection
		searchEnd := numberOfJoltages - remainingNeeded

		// Find the maximum digit within our valid search range [startPos, searchEnd)
		maxVal := -1
		maxIdx := -1
		for i := startPos; i < searchEnd; i++ {
			if b.Joltages[i] > maxVal {
				maxVal = b.Joltages[i]
				maxIdx = i
			}
		}

		// Add this digit to our result
		selected = append(selected, maxVal)

		// Next search must start AFTER the position we just selected (to maintain order)
		startPos = maxIdx + 1
	}

	// Convert the selected digits into a single number
	// Example: [9, 8, 7] with 3 batteries becomes 9*100 + 8*10 + 7 = 987
	joltage := 0
	for i, digit := range selected {
		power := num_of_batteries - i - 1 // First digit gets highest power, last digit gets power 0
		joltage += digit * int(math.Pow10(power))
	}

	return joltage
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

	sum_of_all_joltages_part1 := 0
	sum_of_all_joltages_part2 := 0

	var line string
	line_nr := 0
	for {
		_, err := fmt.Fscanf(file, "%s\n", &line)
		if err != nil {
			break
		}

		fmt.Printf("Processing line %d: %s\n", line_nr, line)
		line_nr++

		battery := CreateBattery(line)
		sum_of_all_joltages_part1 += GetHighestJoltage(battery, 2)
		sum_of_all_joltages_part2 += GetHighestJoltage(battery, 12)
	}
	fmt.Printf("Sum of all highest joltages (2 batteries): %d\n", sum_of_all_joltages_part1)
	fmt.Printf("Sum of all highest joltages (12 batteries): %d\n", sum_of_all_joltages_part2)
}
