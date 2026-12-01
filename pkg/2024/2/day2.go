package day2

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	// arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	// sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Day struct {
	reports []report
}

type report struct {
	levels []int
}

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.reports = make([]report, 0)

	for _, line := range lines {
		spl := strings.Split(line, " ")
		r := report{
			levels: make([]int, len(spl)),
		}
		for i, s := range spl {
			val, err := strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
			r.levels[i] = val
		}
		d.reports = append(d.reports, r)
	}

	return
}

func difference(a, b int) int {
	return b - a
}

func isSafe(val int) bool {
	aval := mathutil.Abs(val)
	return aval > 0 && aval < 4
}

func direction(vals []int) int {
	dirs := 0
	for i := 0; i < len(vals)-1; i++ {
		if vals[i] < vals[i+1] {
			dirs += 1
		}
		if vals[i] > vals[i+1] {
			dirs -= 1
		}
	}
	if dirs > 0 {
		return 1
	}
	if dirs < 0 {
		return -1
	}

	return dirs
}

func levelSafe(levels []int, dir int) int {
	for i := 1; i < len(levels); i++ {
		diff := difference(levels[i-1], levels[i])
		if direction(levels[i-1:i+1]) != dir {
			return 0
		}
		if !isSafe(diff) {
			return 0
		}
	}
	return 1
}

func levelSafeWithDampener(levels []int, dir int) int {
	unsafeCount := 0
	l, r := 0, 1
	skipIdx := -1
	for r < len(levels) {
		diff := difference(levels[l], levels[r])
		if direction(levels[l:r+1]) != dir || !isSafe(diff) {
			unsafeCount += 1
			skipIdx = r
			r += 1
		} else {
			l += 1
			r += 1
		}
		if skipIdx == l {
			l += 1
		}

		if unsafeCount > 1 {
			return 0
		}
	}
	return 1
}

func (d *Day) Part1() interface{} {
	safeCount := 0

	for _, r := range d.reports {
		diff := difference(r.levels[0], r.levels[1])
		if diff == 0 || !isSafe(diff) {
			continue
		}
		dir := direction(r.levels)
		safeCount += levelSafe(r.levels, dir)
		
	}

	return safeCount
}

func (d *Day) Part2() interface{} {
	safeCount := 0

	for i, r := range d.reports {
		diff := difference(r.levels[0], r.levels[1])
		if diff == 0 {
			safeCount += levelSafe(r.levels, direction(r.levels))
			continue
		}
		dir := direction(r.levels)
		safeCount += levelSafeWithDampener(r.levels, dir)
		fmt.Println(i, safeCount)
	}

	return safeCount
}
