package day2

import (
	"log"
	"slices"

	arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	// mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	// sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Day struct {
	// TODO: Change this
	data []string
}

func (d *Day) SetData(dd []string) {
	d.data = dd
}

func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.data = arrayutil.MapTo2D(lines, "")[0]
}

func distance(from, to string) int {
	pattern := []string{"r", "o", "y", "g", "b", "v"}
	fi := slices.Index(pattern, from)
	ti := slices.Index(pattern, to)

	if fi == ti {
		return 6
	}

	if ti-fi < 0 {
		return 6 + (ti - fi)
	}

	return ti - fi
}

func maxDistance(from string, counts map[string]int) (int, string) {
	if counts[from] != 0 {
		return 6, from
	}

	pattern := []string{"r", "o", "y", "g", "b", "v"}
	fi := slices.Index(pattern, from)
	negPattern := slices.Delete(pattern, fi, fi+1)

	type dist struct {
		val  string
		dist int
	}

	maxDist := dist{val: "", dist: 0}

	for _, v := range negPattern {
		if counts[v] == 0 {
			continue
		}

		d := distance(from, v)
		if d > maxDist.dist {
			maxDist.val = v
			maxDist.dist = d
		}
	}

	return maxDist.dist, maxDist.val
}

func (d *Day) Part1() interface{} {
	result := 0
	cur := "r"

	for _, s := range d.data {
		result += distance(cur, s)
		cur = s
	}

	return result
}

func (d *Day) Part2() interface{} {
	result := 0
	counts := arrayutil.Counts(d.data)

	cur := "r"

	for range d.data {
		md, val := maxDistance(cur, counts)
		result += md
		counts[val] -= 1
		cur = val
	}

	return result
}
