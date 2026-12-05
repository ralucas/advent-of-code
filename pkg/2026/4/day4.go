package day4

import (
	"fmt"
	"log"
	"os"
	"strings"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	"github.com/ralucas/advent-of-code/pkg/util/trie"

	arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	// mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
	sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Day struct {
	data []string
}

const unknown = "?"

var unknownByte = unknown[0]

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	d.data = lines
	// d.data = arrayutil.MapTo2D(lines, "")
}

func (d *Day) Part1() interface{} {
	result := 0
	f, _ := os.Create("checkfile.txt")
	for _, line := range d.data {
		score := d.PatternScore2(line)
		f.WriteString(fmt.Sprintf("%s => %d\n", line, score))
		result += score
	}
	f.Close()

	return result
}

func (d *Day) PatternScore(line string) int {
	counts := arrayutil.Counts[string](strings.Split(line, ""))
	countSize := len(counts)
	// base case
	_, ok := counts["?"]
	if ok {
		countSize -= 1
	}
	if countSize <= 1 {
		return 1
	}

	i := 0
	for i < len(line) {
		r := line[i]
		if r == unknownByte {
			break
		}
		i += 1
	}

	score := len(line)
	possibles := "roygbv"
	var tr *trie.Trie
	if i == 0 {
		tr = trie.NewWithChildren([]rune(possibles), len(line))
		i += 1
	} else {
		tr = trie.New(line[:i], len(line))
	}

	if tr.Depth() >= countSize {
		testStrings := tr.StringsMinSize(countSize)

		st := sortutil.Sort(testStrings, func(a, b string) bool {
			return len(a) < len(b)
		})

		for _, s := range st {
			if d.IsPattern(line, s) {
				if len(s) < score {
					return len(s)
				}
			}
		}
	}

	for i < len(line) {
		if line[i] == unknownByte {
			tr.AppendAll([]rune(possibles))
		} else {
			tr.Append(rune(line[i]))
		}

		if tr.Depth() >= countSize {
			testStrings := tr.StringsMinSize(tr.Depth())

			st := sortutil.Sort(testStrings, func(a, b string) bool {
				return len(a) < len(b)
			})

			for _, s := range st {
				if d.IsPattern(line, s) {
					if len(s) < score {
						return len(s)
					}
				}
			}
		}

		i += 1
	}

	return score
}

func (d *Day) IsPattern(orig, poss string) bool {
	for len(poss) < len(orig) {
		poss += poss
	}

	for i := range len(orig) {
		if orig[i] == unknownByte {
			continue
		}
		if orig[i] != poss[i] {
			return false
		}
	}

	return true
}

func (d *Day) PatternScore2(line string) int {
	counts := arrayutil.Counts(strings.Split(line, ""))
	countSize := len(counts)
	// base case
	_, ok := counts["?"]
	if ok {
		countSize -= 1
	}
	if countSize <= 1 {
		return 1
	}

	score := len(line)

	arrline := strings.Split(line, "")

	i, j := 0, countSize
	for i < len(line) {
		for j < len(line) {
			if j-i >= score {
				break
			}
			if d.IsPattern2(arrline, strings.Split(line[i:j], "")) {
				score = min(score, j-i)
			}
			j += 1
		}
		i += 1
		j = min(countSize+i, len(line))
	}

	return score
}

func (d *Day) IsPattern2(orig, poss []string) bool {
	for i := range len(orig) {
		j := i % len(poss)
		if orig[i] == unknown {
			continue
		}
		if poss[j] == unknown {
			poss[j] = orig[i]
		}
		if orig[i] != poss[j] {
			return false
		}
	}

	return true
}

func (d *Day) Part2() interface{} {
	var sb strings.Builder
	for _, line := range d.data {
		sb.WriteString(line)
	}

	bigStr := strings.TrimSpace(sb.String())

	return d.PatternScore2(bigStr)
}
