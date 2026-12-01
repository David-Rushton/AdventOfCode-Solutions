package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/David-Rushton/AdventOfCode-Solutions/tree/main/2026/internal/aoc"
)

func main() {
	fmt.Println("--- Day 1: Dusty Shed ---")
	fmt.Println()

	idCount := map[int]int{}
	for _, value := range aoc.Input {
		idCount[aoc.ToInt(value)]++
	}

	counts := slices.Collect(maps.Values(idCount))
	slices.Sort(counts)

	if aoc.Star == aoc.StarOne {
		slices.Reverse(counts)
	}

	if len(counts) < 3 {
		panic("not enough counts")
	}

	if counts[2] == counts[3] {
		panic("third and fourth counts are equal, no tie-breaker defined")
	}

	result := 1
	for k, v := range idCount {
		if v == counts[0] || v == counts[1] || v == counts[2] {
			if aoc.Star == aoc.StarOne {
				fmt.Printf("Found %d contraptions, gizmos, or apparatuses with id %d\n", v, k)
			} else {
				fmt.Printf("Found %d thingamajig, thingamabob, or screw with id %d\n", v, k)

			}
			result *= k
		}
	}

	fmt.Println()
	fmt.Printf("--- Most Common: %d ---\n", result)
}
