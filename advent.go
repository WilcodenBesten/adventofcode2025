package main

import (
	"fmt"
	"os"

	"wilcodenbesten/adventofcode2025/day1"
	"wilcodenbesten/adventofcode2025/day2"
	"wilcodenbesten/adventofcode2025/day3"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <day>")
		fmt.Println("Available days: day1, day2, ...")
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "day1":
		day1.Run()
	case "day2":
		day2.Run()
	case "day3":
		day3.Run()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		fmt.Println("Available days: day1, day2, ...")
		os.Exit(1)
	}
}
