package day2

import (
	"fmt"
	"os"
	"strings"
)

type idRange struct {
	Min int
	Max int
}

func CreateIDRange(str string) *idRange {
	// Range format is "min-max"
	var min, max int
	fmt.Sscanf(str, "%d-%d", &min, &max)
	return &idRange{
		Min: min,
		Max: max,
	}
}

func GetInvalidNumbersInRange(rng *idRange, validatorFunc func(int) bool) []int {
	invalidNumbers := []int{}
	for i := rng.Min; i <= rng.Max; i++ {
		if validatorFunc(i) {
			invalidNumbers = append(invalidNumbers, i)
		}
	}
	return invalidNumbers
}

func IsNumberInvalid(number int) bool {
	// Number is invalid if it is made only of some sequence of digits repeated twice
	// e.g., 11, 12, 1010
	numStr := fmt.Sprintf("%d", number)
	length := len(numStr)

	if length%2 != 0 {
		return false // Odd length cannot be repeated sequence
	}

	half := length / 2
	firstHalf := numStr[:half]
	secondHalf := numStr[half:]
	return firstHalf == secondHalf
}

func IsNumberInvalidPartTwo(number int) bool {
	// Number an ID is invalid if it is made only of some sequence of digits repeated at least twice.
	// So, 12341234 (1234 two times), 123123123 (123 three times),
	// 1212121212 (12 five times),
	// and 1111111 (1 seven times) are all invalid IDs.
	numStr := fmt.Sprintf("%d", number)
	length := len(numStr)

	for subLen := 1; subLen <= length/2; subLen++ {
		if length%subLen != 0 {
			continue // Must divide evenly
		}
		subStr := numStr[:subLen]
		repeated := true
		for i := subLen; i < length; i += subLen {
			if numStr[i:i+subLen] != subStr {
				repeated = false
				break
			}
		}
		if repeated {
			return true
		}
	}
	return false
}

func Run() {
	fmt.Println("Day 2:")

	part1("day2_input.txt")
}

func part1(inputFile string) {
	// Read the input file that contains multiple ranges, each separated by a comma
	file, err := os.Open("day2/" + inputFile)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	var totalInvalidSumPartOne int
	var totalInvalidSumPartTwo int
	var line string
	_, err = fmt.Fscanf(file, "%s", &line)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	ranges := []string{}
	for _, rngStr := range strings.Split(line, ",") {
		ranges = append(ranges, rngStr)
	}

	for _, rngStr := range ranges {
		rng := CreateIDRange(rngStr)
		invalidNumbersPartOne := GetInvalidNumbersInRange(rng, IsNumberInvalid)
		for _, num := range invalidNumbersPartOne {
			totalInvalidSumPartOne += num
		}
		invalidNumbersPartTwo := GetInvalidNumbersInRange(rng, IsNumberInvalidPartTwo)
		for _, num := range invalidNumbersPartTwo {
			totalInvalidSumPartTwo += num
		}
	}

	fmt.Printf("Part 1 - Total sum of invalid numbers: %d\n", totalInvalidSumPartOne)
	fmt.Printf("Part 2 - Total sum of invalid numbers: %d\n", totalInvalidSumPartTwo)
}
