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

	expected := 3

	if count_times_at_0 != expected {
		t.Errorf("Expected times at %d, got %d", expected, count_times_at_0)
	}
	fmt.Printf("Final position: %d\n", dial.Position)
}
