package day1

import (
	"log"
	"strconv"
	"strings"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	// arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type input struct {
	a1 []int
	a2 []int
}

type Day struct {
	// TODO: Change this
	data *input
}

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	var a1 []int
	var a2 []int

	for _, line := range lines {
		l := strings.Split(line, "   ")
		l1, err := strconv.Atoi(l[0])
		if err != nil {
			panic(err)
		}
		l2, err := strconv.Atoi(l[1])
		if err != nil {
			panic(err)
		}
		a1 = append(a1, l1)
		a2 = append(a2, l2)
	}

	d.data = new(input)

	d.data.a1 = a1
	d.data.a2 = a2

	return
}

func (d *Day) Part1() interface{} {
	a1 := sortutil.QSort(d.data.a1)
	a2 := sortutil.QSort(d.data.a2)
	size := len(a1)

	totalDiff := 0

	for i := 0; i < size; i++ {
		totalDiff += mathutil.Abs(a1[i] - a2[i])
	}

	return totalDiff
}

func (d *Day) Part2() interface{} {
	counts := make(map[int]int)
	for _, val := range d.data.a2 {
		counts[val] += 1
	}

	similarityScore := 0

	for _, val := range d.data.a1 {
		if count, ok := counts[val]; ok {
			similarityScore += (val * count)
		}
	}

	return similarityScore
}
