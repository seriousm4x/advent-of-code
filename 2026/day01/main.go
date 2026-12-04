package main

import (
	"cmp"
	_ "embed"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

//go:embed input.txt
var inputBytes []byte
var lines = strings.Split(string(inputBytes), "\n")

func solvePart1() {
	res := 1
	nums := make(map[string]int)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		nums[line] = nums[line] + 1
	}
	keys := slices.SortedFunc(maps.Keys(nums), func(a, b string) int {
		return cmp.Compare(nums[b], nums[a])
	})
	for _, k := range keys[0:3] {
		num, err := strconv.Atoi(k)
		if err != nil {
			log.Fatalln(err)
		}
		res = res * num
	}
	log.Println("Result of part 1 is:", res)
}

func solvePart2() {
	res := 1
	nums := make(map[string]int)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		nums[line] = nums[line] + 1
	}
	keys := slices.SortedFunc(maps.Keys(nums), func(a, b string) int {
		return cmp.Compare(nums[a], nums[b])
	})
	for _, k := range keys[0:3] {
		num, err := strconv.Atoi(k)
		if err != nil {
			log.Fatalln(err)
		}
		res = res * num
	}
	log.Println("Result of part 2 is:", res)
}

func main() {
	start := time.Now()
	solvePart1()
	solvePart2()
	log.Println("Operation took:", time.Since(start))
}
