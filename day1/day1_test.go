package day1

import (
	"fmt"
	"testing"
)

func TestDial(t *testing.T) {
	dial := CreateDial()

	dial.TurnRight(30)
	if dial.Position != 80 {
		t.Errorf("Expected position 80, got %d", dial.Position)
	}

	dial.TurnLeft(50)
	if dial.Position != 30 {
		t.Errorf("Expected position 30, got %d", dial.Position)
	}

	dial.TurnLeft(31)
	if dial.Position != 99 {
		t.Errorf("Expected position 99, got %d", dial.Position)
	}

	dial.TurnRight(2)
	if dial.Position != 1 {
		t.Errorf("Expected position 1, got %d", dial.Position)
	}
}

func TestDialZeroCrossing(t *testing.T) {
	dial := CreateDial()

	// Test crossing zero going right
	dial.Position = 95
	dial.TurnRight(10) // Should wrap around to 5
	if dial.Position != 5 {
		t.Errorf("Expected position 5, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 1 {
		t.Errorf("Expected PositionZeroPassed 1, got %d", dial.PositionZeroPassed)
	}

	// Test crossing zero going left
	dial.Position = 5
	dial.TurnLeft(10) // Should wrap around to 95
	if dial.Position != 95 {
		t.Errorf("Expected position 95, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 2 {
		t.Errorf("Expected PositionZeroPassed 2, got %d", dial.PositionZeroPassed)
	}

	// Test multiple crossings
	dial.Position = 1
	dial.PositionZeroPassed = 0
	dial.TurnRight(202) // Two full rotations + 2 steps -> should end at 3
	if dial.Position != 3 {
		t.Errorf("Expected position 3, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 2 {
		t.Errorf("Expected PositionZeroPassed 2, got %d", dial.PositionZeroPassed)
	}

	// Test multiple crossings going left
	dial.Position = 50
	dial.PositionZeroPassed = 0
	dial.TurnRight(1000) // Ten full rotations -> should end at 50
	if dial.Position != 50 {
		t.Errorf("Expected position 50, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 10 {
		t.Errorf("Expected PositionZeroPassed 10, got %d", dial.PositionZeroPassed)
	}
}

func TestExampleInput(t *testing.T) {
	dial := CreateDial()

	instructions := []string{
		"L68", "L30", "R48", "L5", "R60",
		"L55", "L1", "L99", "R14", "L82",
	}

	count_times_at_0 := 0

	for _, instruction := range instructions {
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

	expected_times_at_0 := 3

	if count_times_at_0 != expected_times_at_0 {
		t.Errorf("Expected times at %d, got %d", expected_times_at_0, count_times_at_0)
	}

	expected_zero_passes := 6
	if dial.PositionZeroPassed != expected_zero_passes {
		t.Errorf("Expected zero passes %d, got %d", expected_zero_passes, dial.PositionZeroPassed)
	}
	fmt.Printf("Final position: %d\n", dial.Position)
}

func TestHintExample(t *testing.T) {
	// Test case from the hint that helped find the bug
	// Tests that we count every time the dial points to 0,
	// not just when crossing boundaries
	dial := CreateDial()

	// R1000 # +10 (50) 10
	dial.TurnRight(1000)
	if dial.Position != 50 {
		t.Errorf("After R1000: expected position 50, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 10 {
		t.Errorf("After R1000: expected count 10, got %d", dial.PositionZeroPassed)
	}

	// L1000 # +10 (50) 20
	dial.TurnLeft(1000)
	if dial.Position != 50 {
		t.Errorf("After L1000: expected position 50, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 20 {
		t.Errorf("After L1000: expected count 20, got %d", dial.PositionZeroPassed)
	}

	// L50   # +1  (0)  21
	dial.TurnLeft(50)
	if dial.Position != 0 {
		t.Errorf("After L50: expected position 0, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 21 {
		t.Errorf("After L50: expected count 21, got %d", dial.PositionZeroPassed)
	}

	// R1    # +0  (1)  21
	dial.TurnRight(1)
	if dial.Position != 1 {
		t.Errorf("After R1: expected position 1, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 21 {
		t.Errorf("After R1: expected count 21, got %d", dial.PositionZeroPassed)
	}

	// L1    # +1  (0)  22
	dial.TurnLeft(1)
	if dial.Position != 0 {
		t.Errorf("After L1 (from 1): expected position 0, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 22 {
		t.Errorf("After L1 (from 1): expected count 22, got %d", dial.PositionZeroPassed)
	}

	// L1    # +0  (99) 22
	dial.TurnLeft(1)
	if dial.Position != 99 {
		t.Errorf("After L1 (from 0): expected position 99, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 22 {
		t.Errorf("After L1 (from 0): expected count 22, got %d", dial.PositionZeroPassed)
	}

	// R1    # +1  (0)  23
	dial.TurnRight(1)
	if dial.Position != 0 {
		t.Errorf("After R1 (from 99): expected position 0, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 23 {
		t.Errorf("After R1 (from 99): expected count 23, got %d", dial.PositionZeroPassed)
	}

	// R100  # +1  (0)  24
	dial.TurnRight(100)
	if dial.Position != 0 {
		t.Errorf("After R100: expected position 0, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 24 {
		t.Errorf("After R100: expected count 24, got %d", dial.PositionZeroPassed)
	}

	// R1    # +0  (1)  24
	dial.TurnRight(1)
	if dial.Position != 1 {
		t.Errorf("After R1 (from 0): expected position 1, got %d", dial.Position)
	}
	if dial.PositionZeroPassed != 24 {
		t.Errorf("After R1 (from 0): expected count 24, got %d", dial.PositionZeroPassed)
	}
}
