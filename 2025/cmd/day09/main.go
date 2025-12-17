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

	maxRectArea, maxRedGreenRectArea := getMaxRectangleArea(points)
	// maxRedGreenRectArea := getMaxRedGreenRectangleArea(points)

	fmt.Println()
	fmt.Printf("Largest           : %d\n", maxRectArea)
	fmt.Printf("Largest Red/Green : %d\n", maxRedGreenRectArea)
}

func getMaxRectangleArea(points []point) (int, int) {
	type rect struct {
		p1   point
		p2   point
		area int
	}
	var rects []rect

	// Find largest rect.
	var largestRectangleArea int

	for i := range len(points) {
		for j := range len(points) {
			if i == j {
				continue
			}

			area := rectangleArea(points[i], points[j])
			rects = append(rects, rect{points[i], points[j], area})
			if area > largestRectangleArea {
				fmt.Printf(
					" - ✅ Found new largest rectangle %d,%d -> %d,%d == %d\n",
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

	// Find largest red/green rect.
	var largestRedGreenRectangleArea int
	boundary := getBoundary(points)
	exclusionZone := getExclusionZone(point{0, points[0].y}, boundary)
	hasOverlap := getHasOverlap(exclusionZone)

	slices.SortFunc(rects, func(a, b rect) int {
		return b.area - a.area
	})

	for i, r := range rects {
		fmt.Printf(
			" - ❓ Testing rectangle %d of %d                     \r", i, len(rects))

		if !hasOverlap(r.p1, r.p2) {
			largestRedGreenRectangleArea = r.area
			fmt.Printf(
				" - ✅ Found new largest red/green rectangle %d,%d -> %d,%d == %d\n",
				r.p1.x,
				r.p1.y,
				r.p2.x,
				r.p2.y,
				r.area)
			break
		}
	}

	return largestRectangleArea, largestRedGreenRectangleArea
}

func rectangleArea(p1, p2 point) int {
	width := aoc.Abs(p1.x-p2.x) + 1
	height := aoc.Abs(p1.y-p2.y) + 1
	return width * height
}

func getHasOverlap(grid map[point]bool) func(p1, p2 point) bool {
	xIdx := map[int][]point{}
	yIdx := map[int][]point{}

	for k := range grid {
		xIdx[k.x] = append(xIdx[k.x], k)
		yIdx[k.y] = append(yIdx[k.y], k)
	}

	return func(p1, p2 point) bool {
		p12 := point{p1.x, p2.y}
		p21 := point{p2.x, p1.y}

		min := func(a, b int) int { return int(math.Min(float64(a), float64(b))) }
		max := func(a, b int) int { return int(math.Max(float64(a), float64(b))) }

		corners := []point{p1, p12, p2, p21, p1}
		for i := range len(corners) {
			if i == 0 {
				continue
			}

			from := corners[i-1]
			to := corners[i]

			minX := min(from.x, to.x)
			maxX := max(from.x, to.x)
			minY := min(from.y, to.y)
			maxY := max(from.y, to.y)

			if from.x == to.x {
				for _, xPoint := range xIdx[from.x] {
					if xPoint.y >= minY && xPoint.y <= maxY {
						if grid[xPoint] {
							return true
						}
					}
				}
			}

			if from.y == to.y {
				for _, yPoint := range yIdx[from.y] {
					if yPoint.x >= minX && yPoint.x <= maxX {
						if grid[yPoint] {
							return true
						}
					}
				}
			}
		}

		return false
	}
}

func getBoundary(points []point) map[point]bool {
	boundary := map[point]bool{}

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
			boundary[next] = true
		}
	}

	return boundary
}

func getExclusionZone(from point, grid map[point]bool) map[point]bool {
	exclusionZone := map[point]bool{}

	// Find exterior of grid.
	current := from
	for {
		if grid[point{current.x + 1, current.y}] {
			break
		}
		current.x++
	}

	q := []point{current}
	visited := map[point]bool{}

	for len(q) > 0 {
		item := q[0]
		q = q[1:]

		if visited[item] {
			continue
		}
		visited[item] = true

		if grid[item] {
			continue
		}

		var gridNeighbours int
		for x := -1; x <= 1; x++ {
			for y := -1; y <= 1; y++ {
				if x == 0 && y == 0 {
					continue
				}
				neighbour := point{item.x + x, item.y + y}
				if grid[neighbour] {
					gridNeighbours++
				}
			}
		}

		if gridNeighbours == 0 {
			continue
		}

		exclusionZone[item] = true

		q = append(q, point{item.x + 1, item.y})
		q = append(q, point{item.x - 1, item.y})
		q = append(q, point{item.x, item.y + 1})
		q = append(q, point{item.x, item.y - 1})
	}

	return exclusionZone
}
