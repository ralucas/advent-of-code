package day2_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	day2 "github.com/ralucas/advent-of-code/pkg/2026/2"
)

var td day2.Day

func TestMain(m *testing.M) {
	td.PrepareData("../../../test/testdata/2026/2/test_input.txt")

	m.Run()
}

func TestPart1(t *testing.T) {
	tests := []struct {
		input  string
		expect int
	}{{
		input:  "obbvb",
		expect: 16,
	}, {
		input:  "roygbv",
		expect: 11,
	}, {
		input:  "vbgyor",
		expect: 30,
	}, {
		input:  "vvvvvv",
		expect: 35,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			td.SetData(strings.Split(tt.input, ""))
			result := td.Part1()
			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestPart2(t *testing.T) {
tests := []struct {
		input  string
		expect int
	}{{
		input:  "rybryb",
		expect: 32,
	}, {
		input:  "vrvbvg",
		expect: 33,
	}, {
		input:  "groovyyoyo",
		expect: 55,
	}, {
		input:  "roygbvroygbvroygbv",
		expect: 103,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			td.SetData(strings.Split(tt.input, ""))
			result := td.Part2()
			assert.Equal(t, tt.expect, result)
		})
	}
}
