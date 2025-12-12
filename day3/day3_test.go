package day3

import (
	"testing"
)

func TestCreateBattery(t *testing.T) {
	battery := CreateBattery("987654321111111")
	expectedJoltages := []int{9, 8, 7, 6, 5, 4, 3, 2, 1, 1, 1, 1, 1, 1, 1}
	if len(battery.Joltages) != len(expectedJoltages) {
		t.Fatalf("Expected %d joltages, got %d", len(expectedJoltages), len(battery.Joltages))
	}
	for i, joltage := range battery.Joltages {
		if joltage != expectedJoltages[i] {
			t.Errorf("At index %d, expected joltage %d, got %d", i, expectedJoltages[i], joltage)
		}
	}
}

func TestGetHighestJoltageOfTwoBatteries(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
		desc     string
	}{
		{"987654321111111", 98, "first two batteries (9 and 8)"},
		{"811111111111119", 89, "batteries labeled 8 and 9"},
		{"234234234234278", 78, "last two batteries (7 and 8)"},
		{"818181911112111", 92, "largest joltage possible (9 and 2)"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			battery := CreateBattery(tc.input)
			highestJoltage := GetHighestJoltage(battery, 2)
			if highestJoltage != tc.expected {
				t.Errorf("For %s (%s): expected %d, got %d", tc.input, tc.desc, tc.expected, highestJoltage)
			}
		})
	}
}

func TestGetHighestJoltageOfTwelveBatteries(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
		desc     string
	}{
		{"987654321111111", 987654321111, "first two batteries (9 and 8)"},
		{"811111111111119", 811111111119, "batteries labeled 8 and 9"},
		{"234234234234278", 434234234278, "last two batteries (7 and 8)"},
		{"818181911112111", 888911112111, "largest joltage possible (9 and 2)"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			battery := CreateBattery(tc.input)
			highestJoltage := GetHighestJoltage(battery, 12)
			if highestJoltage != tc.expected {
				t.Errorf("For %s (%s): expected %d, got %d", tc.input, tc.desc, tc.expected, highestJoltage)
			}
		})
	}
}
