package main

import (
	_ "embed"
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:embed input
var data string

func byteAtIndex(index int, seed string) byte {
	if 1 <= index && index <= len(seed) {
		return seed[index-1]
	}

	// Every letter past the end of the seed was copied from an earlier position during
	// one of the extension steps. We trace that letter back to the position it was copied
	// from, and keep doing so until we land inside the seed. The seed letter we end up on
	// is the letter at the requested index.
	//
	// The solution is based on triangular numbers (1 + 2 + 3 + ...):
	// https://en.wikipedia.org/wiki/1_%2B_2_%2B_3_%2B_4_%2B_%E2%8B%AF

	// After n steps, the string has grown by n(n+1)/2 letters. Solving that formula for n
	// tells us which step produced the letter at this index.
	n := int(math.Ceil((math.Sqrt(float64(8*(index-len(seed))+1)) - 1) / 2))

	// Plugging n back into the formula gives the index of the last letter added in that step.
	k := ((n * (n + 1)) / 2) + len(seed)

	// Each step copies its letters in reverse, so the last letter added in step n always
	// comes from index n. Each letter before it comes from one index further along, so
	// the source index is n plus the distance from the end of the step.
	next := n + (k - index)

	return byteAtIndex(next, seed)
}

func FindPassword(seed string, start int, length int) string {
	var buf strings.Builder

	for i := start; i < start+length; i++ {
		r := byteAtIndex(i, seed)
		buf.WriteByte(r)
	}

	return buf.String()
}

func main() {
	lines := strings.Split(data, "\n")

	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	length, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])

	fmt.Println("Part 1:", FindPassword(seed, start, length))
	fmt.Println("Part 2:", FindPassword(seed, start+100000000000000, length))
}
