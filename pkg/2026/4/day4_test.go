package day4_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	day4 "github.com/ralucas/advent-of-code/pkg/2026/4"
)

var td day4.Day

func TestMain(m *testing.M) {

	m.Run()
}

func TestIsPattern(t *testing.T) {
	runAll := true

	tests := []struct {
		run     bool
		input   string
		pattern string
		expect  bool
	}{{
		run:     false || runAll,
		input:   "rgbrgbrgbrgbrgb",
		pattern: "rgb",
		expect:  true,
	}, {
		run:     false || runAll,
		input:   "vrv",
		pattern: "vr",
		expect:  true,
	}, {
		run:     false || runAll,
		input:   "vrv",
		pattern: "rv",
		expect:  false,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			result := td.IsPattern(tt.input, tt.pattern)
			assert.Equal(t, tt.expect, result)
		})
	}

}

func TestPatternScore(t *testing.T) {
	runAll := true

	tests := []struct {
		run    bool
		input  string
		expect int
	}{{
		run:    false || runAll,
		input:  "??b?????",
		expect: 1,
	}, {
		run:    false || runAll,
		input:  "???",
		expect: 1,
	}, {
		run:    false || runAll,
		input:  "?rv",
		expect: 2,
	}, {
		run:    false || runAll,
		input:  "rgbrgbrgbr",
		expect: 3,
	}, {
		run:    false || runAll,
		input:  "??bg?v??",
		expect: 4,
	}, {
		run:    false || runAll,
		input:  "o??v???y",
		expect: 5,
	}, {
		run:    false || runAll,
		input:  "????v??o", //vovovovo
		expect: 2,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			if !tt.run {
				t.Skip()
			}
			result := td.PatternScore(tt.input)
			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestPatternScore2(t *testing.T) {
	runAll := true

	tests := []struct {
		run    bool
		input  string
		expect int
	}{{
		run:    false || runAll,
		input:  "??b?????",
		expect: 1,
	}, {
		run:    false || runAll,
		input:  "???",
		expect: 1,
	}, {
		run:    false || runAll,
		input:  "?rv",
		expect: 2,
	}, {
		run:    false || runAll,
		input:  "rgbrgbrgbr",
		expect: 3,
	}, {
		run:    true || runAll,
		input:  "??bg?v??",
		expect: 4,
	}, {
		run:    true || runAll,
		input:  "o??v???y",
		expect: 5,
	}, {
		run:    false || runAll,
		input:  "????v??o", //vovovovo
		expect: 2,
	}}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("test %d", i), func(t *testing.T) {
			if !tt.run {
				t.Skip()
			}
			result := td.PatternScore2(tt.input)
			assert.Equal(t, tt.expect, result)
		})
	}
}

func TestPart1(t *testing.T) {
	td.PrepareData("../../../test/testdata/2026/4/test_input.txt")

	result := td.Part1()
	expect := 16

	assert.Equal(t, expect, result)
}

func TestPart2(t *testing.T) {
	td.PrepareData("../../../test/testdata/2026/4/test_input1.txt")
	result := td.Part2()
	expect := 16

	assert.Equal(t, expect, result)
}
