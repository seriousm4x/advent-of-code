package main

import (
	_ "embed"
	"log"
	"strings"
	"time"
)

//go:embed input.txt
var inputBytes []byte
var lines = strings.Split(string(inputBytes), "\n")

func solvePart1() {
	const waypoints = "roygbv"
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		res := 0
		position := 0
		for _, point := range line {
			next := strings.IndexRune(waypoints, point)
			if next < 0 {
				log.Fatalf("invalid waypoint color: %q", point)
			}
			distance := (next - position + len(waypoints)) % len(waypoints)
			if distance == 0 {
				distance = len(waypoints)
			}
			res += distance
			position = next
		}
		log.Println("Result of part 1 is:", res)
	}
}

func solvePart2() {
	const waypoints = "roygbv"
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var counts [len(waypoints)]int
		for _, point := range line {
			index := strings.IndexRune(waypoints, point)
			if index < 0 {
				log.Fatalf("invalid waypoint color: %q", point)
			}
			counts[index]++
		}

		res := 0
		position := 0
		for range line {
			for distance := len(waypoints); distance > 0; distance-- {
				next := (position + distance) % len(waypoints)
				if counts[next] > 0 {
					counts[next]--
					res += distance
					position = next
					break
				}
			}
		}
		log.Println("Result of part 2 is:", res)
	}
}

func main() {
	start := time.Now()
	solvePart1()
	solvePart2()
	log.Println("Operation took:", time.Since(start))
}
