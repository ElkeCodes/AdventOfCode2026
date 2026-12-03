package day01

import (
	"fmt"
	"sort"
)

func parse(input []string) (map[int]int, error) {
	containers := map[int]int{}
	for _, line := range input {
		var container int
		_, err := fmt.Sscanf(line, "%d", &container)
		if err != nil {
			return nil, fmt.Errorf("invalid input: %v", err)
		}
		containers[container]++
	}
	return containers, nil
}

type containerCount struct {
	container int
	count     int
}

func sortContainers(containers map[int]int) []containerCount {
	sorted := make([]containerCount, 0, len(containers))
	for container, count := range containers {
		sorted = append(sorted, containerCount{container: container, count: count})
	}
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].count != sorted[j].count {
			return sorted[i].count > sorted[j].count
		}
		return sorted[i].container < sorted[j].container
	})
	return sorted
}

func Part1(input []string) (int, error) {
	parsed, err := parse(input)
	if err != nil {
		return 0, err
	}
	sortedContainers := sortContainers(parsed)
	return sortedContainers[0].container * sortedContainers[1].container * sortedContainers[2].container, nil
}

func Part2(input []string) (int, error) {
	parsed, err := parse(input)
	if err != nil {
		return 0, err
	}
	sortedContainers := sortContainers(parsed)
	return sortedContainers[len(sortedContainers)-1].container * sortedContainers[len(sortedContainers)-2].container * sortedContainers[len(sortedContainers)-3].container, nil
}
