package advent2026

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var day1Input = []int{
	57,
	57,
	55,
	57,
	76,
	78,
	57,
	45,
	43,
	78,
	43,
	76,
	43,
	78,
	57,
	45,
	57,
	76,
	43,
	43,
	76,
}

func TestDay1Part1(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{
			day1Input,
			186276,
		},
	}

	for _, test := range tests {
		assert.Equal(t, test.expected, Day1Part1(test.input))
	}
}

func TestDay1Part2(t *testing.T) {
	tests := []struct {
		input    []int
		expected int
	}{
		{
			day1Input,
			193050,
		},
	}

	for _, test := range tests {
		assert.Equal(t, test.expected, Day1Part2(test.input))
	}
}
