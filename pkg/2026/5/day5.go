package day5

import (
	"log"
	"strconv"
	"strings"

	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	"github.com/ralucas/advent-of-code/pkg/util/set"
	"github.com/ralucas/advent-of-code/pkg/util/stack"

	// arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	mathutil "github.com/ralucas/advent-of-code/pkg/util/math"
)

type operation interface {
	Do(int) int
	String() string
	Name() string
}

type microwave struct {
	ops []operation
}

type Day struct {
	data *microwave
}

func atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}

	return val
}

// TODO: Alter this for actual implementation
func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}

	line := fileutil.ReadFileToArray(filepath, "\n")

	buttons := strings.Split(line[0], " ")

	m := new(microwave)

	for _, button := range buttons {
		button = strings.TrimSpace(button)
		button = button[1 : len(button)-1]
		if len(button) == 1 {
			m.ops = append(m.ops, &appender{value: atoi(button)})
		} else if string(button[0]) == "*" {
			m.ops = append(m.ops, &multiplier{value: atoi(string(button[1]))})
		} else if string(button[0]) == "/" {
			m.ops = append(m.ops, &divider{value: atoi(string(button[1]))})
		} else if strings.Contains(button, "->") {
			k, v := atoi(string(button[0])), atoi(string(button[3]))
			m.ops = append(m.ops, &replacer{to: v, from: k})
		} else if button == "oct" {
			m.ops = append(m.ops, &octal{})
		} else if button == "bksp" {
			m.ops = append(m.ops, &bksp{})
		}
	}

	d.data = m
}

func combine(o []operation, ops []operation, maxSize int) [][]operation {
	var output [][]operation
	stk := stack.New(o)
	for !stk.Empty() {
		cur, _ := stk.Pop()

		for _, op := range ops {
			o = append(cur, op)
			if len(o) == maxSize {
				output = append(output, o)
			}
			if len(o) <= (maxSize - 1) {
				stk.Push(o)
			}
		}
	}

	return output
}

func combinations(m *microwave, maxSize int) [][]operation {
	var combos [][]operation
	for _, op := range m.ops {
		combo := combine([]operation{op}, m.ops, maxSize)
		combos = append(combos, combo...)
	}

	return combos
}

func (d *Day) Part1() interface{} {
	combos := combinations(d.data, 3)

	s := set.New[int]()

	for _, ops := range combos {
		result := 0
		for _, op := range ops {
			result = op.Do(result)
		}
		s.Add(result)
	}

	return mathutil.Sum(s.Keys())
}

func (d *Day) Part2() interface{} {
	type tuple struct {
		op       []operation
		value    int
		last     *set.Set[int]
		bouncing bool
	}

	var starts []tuple
	for _, op := range d.data.ops {
		// fmt.Printf("%s: %s\n", op.Name(), op.String())
		if op.Name() == "appender" {
			starts = append(starts, tuple{op: []operation{op}, value: op.Do(0), last: set.New(0)})
		}
	}

	result := 0
	results := set.New(0)
	for _, s := range starts {
		result += s.value
		results.Add(s.value)
	}

	stk := stack.New(starts...)
	for !stk.Empty() {
		cur, _ := stk.Pop()

		for _, op := range d.data.ops {
			nextValue := op.Do(cur.value)
			if results.Has(nextValue) {
				continue
			}

			if nextValue < 10000 {
				newOp := tuple{op: append(cur.op, op), value: nextValue}
				results.Add(nextValue)
				result += nextValue
				stk.Push(newOp)
			}
		}
	}

	return result
}
