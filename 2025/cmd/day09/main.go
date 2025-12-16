package main

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/David-Rushton/AdventOfCode-Solutions/tree/main/2025/internal/aoc"
)

type point struct {
	x int
	y int
}

// > 126194866
// < 4723895540
// < 4726825970
// < 4726825970
func main() {
	fmt.Println("--- Day 9: Movie Theatre ---")
	fmt.Println()

	var points []point

	// Parse.
	for _, line := range aoc.Input {
		elements := strings.Split(line, ",")
		points = append(points, point{
			x: aoc.ToInt(elements[0]),
			y: aoc.ToInt(elements[1])})
	}

	maxRectArea := getMaxRectangleArea(points)
	maxRedGreenRectArea := getMaxRedGreenRectangleArea(points)

	fmt.Println()
	fmt.Printf("Largest           : %d\n", maxRectArea)
	fmt.Printf("Largest Red/Green : %d\n", maxRedGreenRectArea)
}

func getMaxRectangleArea(points []point) int {
	// Find largest rect.
	var largestRectangleArea int

	for i := range len(points) {
		for j := range len(points) {
			if i == j {
				continue
			}

			area := rectangleArea(points[i], points[j])
			if area > largestRectangleArea {
				fmt.Printf(
					" - ✅ Found new largest rectangle from %d,%d -> %d,%d == %d\n",
					points[i].x,
					points[i].y,
					points[j].x,
					points[j].y,
					area)
				largestRectangleArea = area
			}
		}
	}
	fmt.Println()

	return largestRectangleArea
}

func getMaxRedGreenRectangleArea(points []point) any {
	var minRows = math.MaxInt
	var minCols = math.MaxInt
	var rows int
	var cols int
	grid := map[point]bool{}

	// Find red titles.
	for _, p := range points {
		grid[p] = true

		if p.y > rows {
			rows = p.y
		}

		if p.y < minRows {
			minRows = p.y
		}

		if p.x < minCols {
			minCols = p.x
		}

		if p.x > cols {
			cols = p.x
		}
	}

	// Find green titles (boundary).
	for i := range points {
		var current point = points[i]
		var last point
		switch i {
		case 0:
			last = points[len(points)-1]
		default:
			last = points[i-1]
		}

		next := current
		for next != last {
			switch {
			case current.x > last.x:
				next.x--
			case current.x < last.x:
				next.x++
			case current.y < last.y:
				next.y++
			case current.y > last.y:
				next.y--
			}
			grid[next] = true
		}
	}

	// Find largest red/green rect.
	var result int
	isContained := getIsContained(points, grid)
	visited := map[string]bool{}

	// DEBUG: Remove later.
	for y := minRows; y <= rows; y++ {
		p := point{0, y}
		contained := isContained(p)
		if contained {
			fmt.Printf(" - ❌ Error y: %d\n", p.y)
		}
	}
	// os.Exit(0)
	// DEBUG: Remove later.

	for i := range len(points) {
		p1 := points[i]
		for j := range len(points) {
			if i == j {
				continue
			}

			pointsKey := getPointsKey(p1, points[j])
			if visited[pointsKey] {
				continue
			}
			visited[pointsKey] = true

			p2 := points[j]
			p3 := point{p1.x, p2.y}
			p4 := point{p2.x, p1.y}
			p5 := point{
				x: (p1.x + p2.x) / 2,
				y: (p1.y + p2.y) / 2,
			}

			var contained bool
			if isContained(p1) && isContained(p2) && isContained(p3) && isContained(p4) && isContained(p5) {
				contained = true
			}

			if !contained {
				fmt.Printf(" - ❌ rejected %d,%d -> %d,%d\n", p1.x, p1.y, p2.x, p2.y)
				continue
			}

			area := rectangleArea(p1, p2)
			if area > result {
				// if contained {
				fmt.Printf(
					" - ✅ Found new largest red/green rectangle from %d,%d -> %d,%d == %d\n",
					p1.x,
					p1.y,
					p2.x,
					p2.y,
					area)
				result = area
			}

			// debugPrint(p1, p2, p3, p4, p5, grid, rows, cols)
		}
	}

	return result
}

func debugPrint(p1, p2, p3, p4, p5 point, grid map[point]bool, rows, cols int) {
	for y := range rows + 1 {
		for x := range cols + 1 {
			p := point{x, y}

			switch {
			case p == p5:
				fmt.Print("!")
			case p == p1 || p == p2:
				fmt.Print("@")
			case p == p3 || p == p4:
				fmt.Print("x")
			case grid[p]:
				fmt.Print("#")
			default:
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println()

	fmt.Scanln("press enter to continue")
	fmt.Println()

}

func getPointsKey(p1, p2 point) string {
	var minP point
	var maxP point
	if p1.x == p2.x {
		if p1.y < p2.y {
			minP = p1
			maxP = p2
		} else {
			minP = p2
			maxP = p1
		}
	}

	if p1.x < p2.x {
		minP = p1
		maxP = p2
	} else {
		minP = p2
		maxP = p1
	}

	return fmt.Sprintf("%d,%d->%d,%d", minP.x, minP.y, maxP.x, maxP.y)
}

func rectangleArea(p1, p2 point) int {
	width := aoc.Abs(p1.x-p2.x) + 1
	height := aoc.Abs(p1.y-p2.y) + 1
	return width * height
}

func getIsContained(points []point, grid map[point]bool) func(p point) bool {
	idx := map[int][]point{}

	// Find vertical lines
	for i := range points {
		var current point = points[i]
		var last point
		switch i {
		case 0:
			last = points[len(points)-1]
		default:
			last = points[i-1]
		}

		idx[current.y] = append(idx[current.y], current)

		next := current
		for next != last {
			switch {
			case current.x > last.x:
				next.x--
			case current.x < last.x:
				next.x++
			case current.y < last.y:
				next.y++
				idx[next.y] = append(idx[next.y], next)
			case current.y > last.y:
				next.y--
				idx[next.y] = append(idx[next.y], next)
			}
		}
	}

	// Sort rows.
	for k := range idx {
		idx[k] = deduplicate(idx[k])
		slices.SortFunc(idx[k], func(a, b point) int {
			return a.x - b.x
		})
	}

	verticalGrid := map[point]bool{}
	for _, v := range idx {
		for _, ik := range v {
			verticalGrid[point{ik.x, ik.y}] = true
		}
	}
	// debugPrint(point{}, point{}, point{}, point{}, point{}, verticalGrid, 12, 12)

	return func(p point) bool {
		var crossings int

		if grid[p] {
			return true
		}

		xItems := idx[p.y]
		for _, item := range xItems {
			if item.x < p.x {
				continue
			}
			crossings++
		}

		return crossings%2 == 1
	}
}

func deduplicate(points []point) []point {
	seen := map[point]bool{}
	var result []point
	for _, p := range points {
		if !seen[p] {
			seen[p] = true
			result = append(result, p)
		}
	}
	return result
}
