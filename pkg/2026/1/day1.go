package day1

import (
	"log"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	
	arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	// mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Day struct {
	data []int
}

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.data = arrayutil.MapToInt(lines)

	return
}

func (d *Day) Part1() interface{} {
	svals := d.sortedValues()
	result := 1
	for i := 0; i < 3; i++ {
		result *= svals[i].Val.(int)
	}

	return result
}

func (d *Day) Part2() interface{} {
	svals := d.sortedValues()
	result := 1
	for i := len(svals)-1; i > len(svals) - 4; i-- {
		result *= svals[i].Val.(int)
	}

	return result
}

func (d *Day) sortedValues() []sortutil.Tuple[int] {
	counts := make(map[int]int)
	for _, val := range d.data {
		_, ok := counts[val]
		if ok {
			counts[val] += 1
		} else {
			counts[val] = 1
		}
	}

	vals := make([]sortutil.Tuple[int], len(counts))
	i := 0
	for k, cnt := range counts {
		t := sortutil.Tuple[int]{
			Val: k,
			Rank: cnt,
		}
		vals[i] = t
		i += 1
	}

	return sortutil.SortTuple(vals, func(a, b sortutil.Tuple[int]) int {
		if a.Rank > b.Rank {
			return -1
		}
		return 1
	})

}