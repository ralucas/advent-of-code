package day5_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	day5 "github.com/ralucas/advent-of-code/pkg/2026/5"
)

var td day5.Day

func TestMain(m *testing.M) {
	td.PrepareData("../../../test/testdata/2026/5/test_input.txt")

	m.Run()
}

func TestPart1(t *testing.T) {
	result := td.Part1()
	expect := 4268

	assert.Equal(t, expect, result)
}

func TestPart2(t *testing.T) {
	result := td.Part2()
	expect := 35332647

	assert.Equal(t, expect, result)
}
