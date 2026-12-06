package day6_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	day6 "github.com/ralucas/advent-of-code/pkg/2026/6"
)

var td day6.Day

func TestMain(m *testing.M) {
	td.PrepareData("../../../test/testdata/2026/6/test_input.txt")

	m.Run()
}

func TestPart1(t *testing.T) {
	result := td.Part1()
	expect := 6

	assert.Equal(t, expect, result)
}

func TestPart2(t *testing.T) {
	testCoords := map[int]day6.Point{
		1: day6.NewPoint(11, 20),
		2: day6.NewPoint(10, 22),
		3: day6.NewPoint(12, 20),
	}
	td.SetCoords(testCoords)
	result := td.Part2()
	expect := "12,22"

	assert.Equal(t, expect, result)
}
