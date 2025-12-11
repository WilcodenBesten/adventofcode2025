package day2

import (
	"testing"
)

func TestCreateIDRange(t *testing.T) {
	idRange := CreateIDRange("10-20")
	if idRange.Min != 10 {
		t.Errorf("Expected Min 10, got %d", idRange.Min)
	}
	if idRange.Max != 20 {
		t.Errorf("Expected Max 20, got %d", idRange.Max)
	}

	idRange = CreateIDRange("1188511880-1188511890")
	if idRange.Min != 1188511880 {
		t.Errorf("Expected Min 1188511880, got %d", idRange.Min)
	}
	if idRange.Max != 1188511890 {
		t.Errorf("Expected Max 1188511890, got %d", idRange.Max)
	}
}

func TestIsNumberInvalid(t *testing.T) {
	invalidNumbers := []int{11, 22, 99, 1010, 1188511885, 222222, 446446, 38593859}
	validNumbers := []int{1234, 1122, 123456, 123321, 111222}
	edgeCases := []int{0101}

	for _, num := range invalidNumbers {
		if !IsNumberInvalid(num) {
			t.Errorf("Expected number %d to be invalid", num)
		}
	}

	for _, num := range validNumbers {
		if IsNumberInvalid(num) {
			t.Errorf("Expected number %d to be valid", num)
		}
	}

	for _, num := range edgeCases {
		if IsNumberInvalid(num) {
			t.Errorf("Expected edge case number %d to be valid", num)
		}
	}
}

func TestGetInvalidNumbersInRangeAndGetSum(t *testing.T) {
	tests := []struct {
		name            string
		rangeStr        string
		expectedInvalid []int
	}{
		{"11-22 has two invalid IDs", "11-22", []int{11, 22}},
		{"95-115 has one invalid ID", "95-115", []int{99}},
		{"998-1012 has one invalid ID", "998-1012", []int{1010}},
		{"1188511880-1188511890 has one invalid ID", "1188511880-1188511890", []int{1188511885}},
		{"222220-222224 has one invalid ID", "222220-222224", []int{222222}},
		{"1698522-1698528 contains no invalid IDs", "1698522-1698528", []int{}},
		{"446443-446449 has one invalid ID", "446443-446449", []int{446446}},
		{"38593856-38593862 has one invalid ID", "38593856-38593862", []int{38593859}},
	}

	sum_of_invalids := 0

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := CreateIDRange(tt.rangeStr)
			invalidNumbers := GetInvalidNumbersInRange(rng, IsNumberInvalid)

			for _, num := range invalidNumbers {
				sum_of_invalids += num
			}

			if len(invalidNumbers) != len(tt.expectedInvalid) {
				t.Errorf("Expected %d invalid numbers, got %d", len(tt.expectedInvalid), len(invalidNumbers))
			}

			for i, num := range tt.expectedInvalid {
				if i >= len(invalidNumbers) || invalidNumbers[i] != num {
					t.Errorf("Expected invalid number %d at index %d, got %d", num, i, invalidNumbers[i])
				}
			}
		})
	}

	if sum_of_invalids != 1227775554 {
		t.Errorf("Expected sum_of_invalids to be 1227775554, got %d", sum_of_invalids)
	}
}

func TestIsNumberInvalidPartTwo(t *testing.T) {
	invalidNumbers := []int{11, 22, 99, 1010, 1212, 123123, 1111111, 222222, 446446, 38593859, 12341234}
	validNumbers := []int{1234, 1122, 123456, 123321, 111222}
	edgeCases := []int{0101}

	for _, num := range invalidNumbers {
		if !IsNumberInvalidPartTwo(num) {
			t.Errorf("Expected number %d to be invalid (part two)", num)
		}
	}

	for _, num := range validNumbers {
		if IsNumberInvalidPartTwo(num) {
			t.Errorf("Expected number %d to be valid (part two)", num)
		}
	}

	for _, num := range edgeCases {
		if IsNumberInvalidPartTwo(num) {
			t.Errorf("Expected edge case number %d to be valid (part two)", num)
		}
	}
}

func TestGetInvalidNumbersInRangePartTwoAndGetSum(t *testing.T) {
	tests := []struct {
		name            string
		rangeStr        string
		expectedInvalid []int
	}{
		{"11-22 still has two invalid IDs", "11-22", []int{11, 22}},
		{"95-115 now has two invalid IDs", "95-115", []int{99, 111}},
		{"998-1012 now has two invalid IDs", "998-1012", []int{999, 1010}},
		{"1188511880-1188511890 still has one invalid ID", "1188511880-1188511890", []int{1188511885}},
		{"222220-222224 still has one invalid ID", "222220-222224", []int{222222}},
		{"1698522-1698528 still contains no invalid IDs", "1698522-1698528", []int{}},
		{"446443-446449 still has one invalid ID", "446443-446449", []int{446446}},
		{"38593856-38593862 still has one invalid ID", "38593856-38593862", []int{38593859}},
		{"565653-565659 now has one invalid ID", "565653-565659", []int{565656}},
		{"824824821-824824827 now has one invalid ID", "824824821-824824827", []int{824824824}},
		{"2121212118-2121212124 now has one invalid ID", "2121212118-2121212124", []int{2121212121}},
	}

	sum_of_invalids := 0

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := CreateIDRange(tt.rangeStr)
			invalidNumbers := GetInvalidNumbersInRange(rng, IsNumberInvalidPartTwo)

			for _, num := range invalidNumbers {
				sum_of_invalids += num
			}

			if len(invalidNumbers) != len(tt.expectedInvalid) {
				t.Errorf("Expected %d invalid numbers, got %d", len(tt.expectedInvalid), len(invalidNumbers))
			}

			for i, num := range tt.expectedInvalid {
				if i >= len(invalidNumbers) || invalidNumbers[i] != num {
					t.Errorf("Expected invalid number %d at index %d, got %d", num, i, invalidNumbers[i])
				}
			}
		})
	}

	if sum_of_invalids != 4174379265 {
		t.Errorf("Expected sum_of_invalids to be 4174379265, got %d", sum_of_invalids)
	}
}
