package day6

import (
	"log"
	"regexp"

	arrayutil "github.com/ralucas/advent-of-code/pkg/util/array"
	fileutil "github.com/ralucas/advent-of-code/pkg/util/file"
	maputil "github.com/ralucas/advent-of-code/pkg/util/map"
	"github.com/ralucas/advent-of-code/pkg/util/queue"
	"github.com/ralucas/advent-of-code/pkg/util/set"
	// bitutil "github.com/ralucas/advent-of-code/pkg/util/bit"
	// sortutil "github.com/ralucas/advent-of-code/pkg/util/sort"
)

type Direction int

const (
	West Direction = iota
	East
	South
	North
)

type Point struct {
	x int
	y int
}

func NewPoint(x, y int) Point {
	return Point{x: x, y: y}
}

type Day struct {
	data   map[int][]int
	coords map[int]Point
}

func (d *Day) SetCoords(m map[int]Point) {
	d.coords = m
}

func (d *Day) PrepareData(filepath string) {
	if filepath == "" {
		log.Fatalf("Missing input file")
	}
	lines := fileutil.ReadFileToArray(filepath, "\n")

	re := regexp.MustCompile("[-,]")

	adjMap := make(map[int][]int)
	for _, line := range lines {
		spl := re.Split(line, -1)
		splInts := arrayutil.MapToInt(spl)
		key := splInts[0]

		adjMap = maputil.Append(adjMap, key, splInts[1:]...)
	}

	d.data = adjMap
}

func (d *Day) getConnections() map[int]*set.Set[int] {
	connections := make(map[int]*set.Set[int])
	for k, v := range d.data {
		_, ok := connections[k]
		if ok {
			connections[k].Add(v...)
		} else {
			connections[k] = set.New(v...)
		}

		for _, val := range v {
			_, ok := connections[val]
			if ok {
				connections[val].Add(k)
			} else {
				connections[val] = set.New(k)
			}
		}
	}

	return connections
}

func (d *Day) Part1() interface{} {
	connections := d.getConnections()
	// Closeness Centrality - use BFS - Queue
	maxCloseness := struct {
		val   int
		score float64
	}{}
	for k := range connections {
		// BFS from each node to calculate score
		q := queue.New(k)
		seen := set.New[int]()
		level := 0
		score := float64(0)

		for !q.Empty() {
			for range q.Size() {
				node, _ := q.Pop()
				if !seen.Has(node) {
					if level > 0 {
						score += 1. / float64(level)
					}
					q.Push(connections[node].Keys()...)
					seen.Add(node)
				}
			}
			level += 1
		}

		if score > maxCloseness.score {
			maxCloseness.score = score
			maxCloseness.val = k
		}
	}

	return maxCloseness.val
}

func (d *Day) Part2() interface{} {
	if d.coords == nil {
		starts := map[int]Point{
			1: NewPoint(47, 30),
			2: NewPoint(29, 59),
			3: NewPoint(56, 35),
		}
		d.SetCoords(starts)
	}

	connections := d.getConnections()
	coords := d.coords

	// BFS from each node to calculate score
	q := queue.New(1, 2, 3)
	seen := set.New[int]()

	for !q.Empty() {
		for range q.Size() {
			node, _ := q.Pop()
			if !seen.Has(node) {
				point, ok := coords[node]
				if !ok {
					continue
				}
				for _, conn := range connections[node].Keys() {
					if _, ok := coords[conn]; !ok {
						dir := getDirection(node, conn)
						coords[conn] = calculateCoord(point, dir)
					}
				}
				q.Push(connections[node].Keys()...)
				seen.Add(node)
			}
		}
	}

	return coords[2026]
}

// triangulate
func getDirection(from, tos int) Direction {
	return West
}

func calculateCoord(pt Point, dir Direction) Point {
	switch dir {
	case West:
		return NewPoint(pt.x-1, pt.y)
	case East:
		return NewPoint(pt.x+1, pt.y)
	case South:
		return NewPoint(pt.x, pt.y-1)
	case North:
		return NewPoint(pt.x, pt.y+1)
	default:
		panic("bad dir")
	}
}
