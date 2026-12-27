// Package advent2026 implements the Advent of Code 2026 solutions
package advent2026

import (
	"sort"

	log "github.com/sirupsen/logrus"
)

func uniqueIdsDescendingOrderOfUsage(data []int) []int {
	counts := map[int]int{}
	for index := 0; index < len(data); index++ {
		counts[data[index]]++
	}

	// Creates the list of keys sorted by their counts in descending order
	keys := make([]int, 0, len(counts))

	for key := range counts {
		keys = append(keys, key)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	log.Debugf("Keys: %+v", keys)

	return keys
}

// Day1Part1 returns the multiple of the most common ids in the list
func Day1Part1(data []int) (multipleOfMostCommon int) {
	sortedKeys := uniqueIdsDescendingOrderOfUsage(data)

	return sortedKeys[0] * sortedKeys[1] * sortedKeys[2]
}

// Day1Part2 returns the multiple of the least common ids in the list
func Day1Part2(data []int) (multipleOfLeastCommon int) {
	sortedKeys := uniqueIdsDescendingOrderOfUsage(data)
	countOfKeys := len(sortedKeys)

	return sortedKeys[countOfKeys-1] * sortedKeys[countOfKeys-2] * sortedKeys[countOfKeys-3]
}
