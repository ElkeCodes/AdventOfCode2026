package days

import (
	"fmt"
	"os"
	"strings"
)

func ReadInput(inputPath string) []string {
	lines, err := ReadInputLines(inputPath)
	if err != nil {
		panic(err)
	}
	return lines
}

func ReadInputLines(inputPath string) ([]string, error) {
	input, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, fmt.Errorf("read input %q: %w", inputPath, err)
	}
	return SplitLines(input), nil
}

func SplitLines(input []byte) []string {
	if len(input) == 0 {
		return []string{}
	}
	text := strings.ReplaceAll(string(input), "\r\n", "\n")
	return strings.Split(strings.TrimSuffix(text, "\n"), "\n")
}
