package day3

import (
	"fmt"
	"log"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	"github.com/ralucas/advent-of-code/pkg/util/set"
	sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"

	arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
)

type Day struct {
	data [][]string
}

type location struct {
	row int
	col int
}

func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.data = arrayutil.MapTo2D(lines, "")
}

func (d *Day) Part1() interface{} {
	locations, locMap := d.getLocations()
	count := 0

	for _, loc := range locations {
		maxSq := min(len(d.data)-loc.row, len(d.data[loc.row])-loc.col) - 1
		if maxSq == 0 {
			continue
		}

		for i := 1; i < maxSq+1; i++ {
			countIt := true
			corners := []location{{
				row: loc.row + i,
				col: loc.col,
			}, {
				row: loc.row,
				col: loc.col + i,
			}, {
				row: loc.row + i,
				col: loc.col + i,
			}}

			for _, corner := range corners {
				_, ok := locMap[corner.row]
				if !ok {
					countIt = false
					break
				}
				_, ok = locMap[corner.row][corner.col]
				if !ok {
					countIt = false
					break
				}
			}
			if countIt {
				count += 1
			}
		}
	}

	return count
}

func (d *Day) Part2() interface{} {
	locations, locMap := d.getLocations()
	count := 0

	seen := set.New[string]()
	for _, loc := range locations {
		maxSq := len(d.data) - 1

		maxRot := max(loc.col, loc.row)

		for i := 1; i < maxSq+1; i++ {
			for rot := 0; rot < maxRot+1; rot++ {
				countIt := true
				corners := []location{{
					// bottom left
					row: loc.row + i - rot,
					col: loc.col - rot,
				}, {
					// top right
					row: loc.row + rot,
					col: loc.col + i - rot,
				}, {
					// bottom right
					row: loc.row + i,
					col: loc.col + i - (2 * rot),
				}}
				key := keyify(loc, corners[0], corners[1], corners[2])
				if seen.Has(key) {
					continue
				}
				seen.Add(key)
				for _, corner := range corners {
					_, ok := locMap[corner.row]
					if !ok {
						countIt = false
						break
					}
					_, ok = locMap[corner.row][corner.col]
					if !ok {
						countIt = false
						break
					}
				}
				if countIt {
					count += 1
				}
			}
		}
	}

	return count
}

func (d *Day) getLocations() ([]location, map[int]map[int]struct{}) {
	locations := make([]location, 0)
	locMap := make(map[int]map[int]struct{})

	for i := range d.data {
		for j := range d.data[i] {
			repr := d.data[i][j]
			if repr == "#" {
				locations = append(locations, location{row: i, col: j})
				if _, ok := locMap[i]; ok {
					locMap[i][j] = struct{}{}
				} else {
					locMap[i] = make(map[int]struct{})
					locMap[i][j] = struct{}{}
				}
			}
		}
	}

	return locations, locMap
}

func keyify(locs ...location) string {
	s := ""

	lints := make([]sortutil.Tuple[int], len(locs))
	for i, loc := range locs {
		lints[i].VecVal = []sortutil.Value{loc.row, loc.col}
	}

	sorted := sortutil.SortTuple(lints, func(a, b sortutil.Tuple[int]) bool {
		if a.VecVal[0].(int) < b.VecVal[0].(int) {
			return true
		}

		if a.VecVal[0].(int) == b.VecVal[0].(int) {
			if a.VecVal[1].(int) < b.VecVal[1].(int) {
				return true
			}
			return false
		}

		return false
	})

	for i := range sorted {
		s += fmt.Sprintf("%d%d", sorted[i].VecVal[0], sorted[i].VecVal[1])
	}

	return s
}
