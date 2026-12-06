package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input
var data string

func MakeGrid(data string) map[int][]int {
	grid := make(map[int][]int)

	for line := range strings.SplitSeq(data, "\n") {
		parts := strings.Split(line, "-")
		node, _ := strconv.Atoi(parts[0])
		newCon := make([]int, 0)

		for rest := range strings.SplitSeq(parts[1], ",") {
			connected, _ := strconv.Atoi(rest)
			newCon = append(newCon, connected)
			grid[connected] = append(grid[connected], node)
		}

		_, ok := grid[node]
		if ok {
			grid[node] = append(grid[node], newCon...)
		} else {
			grid[node] = newCon
		}
	}

	return grid
}

type NodeDistance struct {
	node     int
	distance int
}

func MaxDistanceToOtherNodes(node int, g map[int][]int) int {
	q := make([]NodeDistance, 0)
	q = append(q, NodeDistance{node: node, distance: 0})

	seen := make(map[int]int)
	seen[node] = 1
	maxDistance := 0

	for len(q) > 0 {
		next := q[0]
		q = q[1:]

		if next.distance > maxDistance {
			maxDistance = next.distance
		}

		for _, neighbor := range g[next.node] {
			_, ok := seen[neighbor]
			if !ok {
				q = append(q, NodeDistance{node: neighbor, distance: next.distance + 1})
				seen[neighbor] = 1
			}
		}
	}

	return maxDistance
}

func FindMiddle(g map[int][]int) int {
	middleNode := 0
	minDist := len(g)

	for node := range g {
		dist := MaxDistanceToOtherNodes(node, g)
		if dist < minDist {
			minDist = dist
			middleNode = node
		}
	}

	return middleNode
}

type Position struct {
	x int
	y int
}

type PositionDistance struct {
	pos      Position
	distance int
}

func DistanceBetween(start int, finish int, g map[int][]int) int {
	q := make([]NodeDistance, 0)
	q = append(q, NodeDistance{node: start, distance: 0})

	seen := make(map[int]int)
	seen[start] = 1

	for len(q) > 0 {
		next := q[0]
		q = q[1:]

		if next.node == finish {
			return next.distance
		}

		for _, neighbor := range g[next.node] {
			_, ok := seen[neighbor]
			if !ok {
				q = append(q, NodeDistance{node: neighbor, distance: next.distance + 1})
				seen[neighbor] = 1
			}
		}
	}

	return 0
}

func EnumerateNodesAtDistance(starting Position, distance int) map[Position]int {
	q := make([]PositionDistance, 0)
	q = append(q, PositionDistance{pos: starting, distance: 0})

	seen := make(map[Position]int)
	seen[starting] = 1

	reachable := make(map[Position]int)

	for len(q) > 0 {
		next := q[0]
		q = q[1:]

		if next.distance == distance {
			reachable[next.pos] = 1
			continue
		}

		neighbors := [4]Position{{-1, 0}, {0, -1}, {0, 1}, {1, 0}}
		for _, neighbor := range neighbors {
			newPos := Position{x: next.pos.x + neighbor.x, y: next.pos.y + neighbor.y}
			_, ok := seen[newPos]
			if !ok {
				q = append(q, PositionDistance{newPos, next.distance + 1})
				seen[newPos] = 1
			}
		}
	}

	return reachable
}

func Intersect(a map[Position]int, b map[Position]int) map[Position]int {
	intersection := make(map[Position]int)
	for item := range a {
		_, ok := b[item]
		if ok {
			intersection[item] = 1
		}
	}

	return intersection
}

func PossibleNodeLocations(node int, g map[int][]int) map[Position]int {
	known := []Position{{47, 30}, {29, 59}, {56, 35}}

	reachable := make(map[Position]int)
	for i, point := range known {
		next := EnumerateNodesAtDistance(point, DistanceBetween(i+1, node, g))
		if len(reachable) == 0 {
			reachable = next
		} else {
			reachable = Intersect(reachable, next)
		}
	}

	return reachable
}

func TriageNodeLocation(node int, possible map[Position]int, vertex map[Position]int, vertexNode int, g map[int][]int) map[Position]int {
	for v := range vertex {
		narrows := EnumerateNodesAtDistance(v, DistanceBetween(vertexNode, node, g))
		intersection := Intersect(possible, narrows)

		if len(intersection) == 1 {
			return intersection
		}
	}

	return map[Position]int{}
}

func FindNode(node int, g map[int][]int) map[Position]int {
	possible := PossibleNodeLocations(node, g)

	for n := range g {
		if len(g[n]) == 2 {
			// Find a vertex first.
			vertexLocations := PossibleNodeLocations(n, g)
			// Using the extra points, narrow down possible node locations.
			triaged := TriageNodeLocation(node, possible, vertexLocations, n, g)

			if len(triaged) == 1 {
				return triaged
			}
		}
	}

	return map[Position]int{}
}

func main() {
	grid := MakeGrid(data)

	fmt.Println("Part 1:", FindMiddle(grid))
	fmt.Println("Part 2:", FindNode(2026, grid))
}
