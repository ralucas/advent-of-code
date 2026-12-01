package day3

import (
	"log"
	"strconv"
	"strings"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	// arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	// mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	// sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Day struct {
	// TODO: Change this
	data []string
}

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.data = lines

	return
}

func extractFn(s string) []int {
	prefix := "mul("
	ps := s[:4]
	if ps != prefix {
		return nil
	}

	vals := make([]int, 0)
	sval := make([]byte, 0)
	i := 4
	for i < len(s) {
		switch s[i] {
		case '0','1','2','3','4','5','6','7','8','9':
			sval = append(sval, s[i])
		case ',', ')':
			val, err := strconv.Atoi(string(sval))
			if err != nil {
				panic(err)
			}
			vals = append(vals, val)
			if s[i] == ')' {
				return vals
			}
			sval = make([]byte, 0)
		default:
			return nil
		}
		i += 1
	}

	return nil
}

func muls(line string) [][]int {
	muls := make([][]int, 0)

	for i := range line {
		b := line[i]
		if b == 'm' {
			vals := extractFn(line[i:])
			if vals != nil {
				muls = append(muls, vals)
			}
		}
	}

	return muls
}

func (d *Day) Part1() interface{} {
	fns := make([][]int, 0)
	for _, line := range d.data {
		m := muls(line)
		fns = append(fns, m...)
	}

	total := 0
	for _, vals := range fns {
		n := vals[0] * vals[1]
		total += n
	}
	return total
}

func isDo(s string) bool {
	return strings.HasPrefix(s, "do()")
}

func (d *Day) Part2() interface{} {
	mull := make([][]int, 0)
	for _, line := range d.data {
		for i := range line {
			b := line[i]
			if b == 'd' {
				if isDo(line[i:]) {
					vals := muls(line[i:])
					if vals != nil {
						mull = append(mull, vals...)
					}
				}
			}
		}
	}

	total := 0
	for _, vals := range mull {
		n := vals[0] * vals[1]
		total += n
	}
	return total
}
