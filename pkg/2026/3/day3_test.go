package day3_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	day3 "github.com/ralucas/advent-of-code/pkg/2026/3"
)

var td day3.Day

func TestMain(m *testing.M) {

	m.Run()
}

func TestPart1(t *testing.T) {
	runAll := true

	tests := []struct {
		run    bool
		file   int
		expect int
	}{{
		run:    false || runAll,
		file:   0,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   1,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   2,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   3,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   4,
		expect: 2,
	}, {
		run:    false || runAll,
		file:   5,
		expect: 2,
	}, {
		run:    false || runAll,
		file:   6,
		expect: 2,
	}, {
		run:    false || runAll,
		file:   7,
		expect: 2,
	}, {
		run:    false || runAll,
		file:   8,
		expect: 5,
	}, {
		run:    false || runAll,
		file:   9,
		expect: 30,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			if !tt.run {
				t.Skip()
			}

			td.PrepareData(fmt.Sprintf("../../../test/testdata/2026/3/test_input_%d.txt", tt.file))
			result := td.Part1()

			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestPart2(t *testing.T) {
	runAll := true

	tests := []struct {
		run    bool
		file   int
		expect int
	}{{
		run:    false || runAll,
		file:   10,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   11,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   12,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   13,
		expect: 1,
	}, {
		run:    false || runAll,
		file:   14,
		expect: 6,
	}, {
		run:    false || runAll,
		file:   15,
		expect: 6,
	}, {
		run:    false || runAll,
		file:   16,
		expect: 5,
	}, {
		run:    false || runAll,
		file:   17,
		expect: 196,
	}}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("test %d", tt.file), func(t *testing.T) {
			if !tt.run {
				t.Skip()
			}

			td.PrepareData(fmt.Sprintf("../../../test/testdata/2026/3/test_input_%d.txt", tt.file))
			result := td.Part2()

			assert.Equal(t, tt.expect, result)
		})
	}
}
