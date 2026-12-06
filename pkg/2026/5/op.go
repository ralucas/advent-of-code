package day5

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// appender
type appender struct {
	value int
}

func (o *appender) Do(in int) int {
	if in == 0 {
		return o.value
	}

	return (in * 10) + o.value
}

func (o *appender) String() string {
	return fmt.Sprintf("[%d]", o.value)
}

func (o *appender) Name() string {
	return "appender"
}

// divider
type divider struct {
	value int
}

func (o *divider) Do(in int) int {
	if in == 0 {
		return in
	}

	return int(in / o.value)
}

func (o *divider) String() string {
	return fmt.Sprintf("[/%d]", o.value)
}

func (o *divider) Name() string {
	return "divider"
}

// multiplier
type multiplier struct {
	value int
}

func (o *multiplier) Do(in int) int {
	if in == 0 {
		return in
	}

	return in * o.value
}

func (o *multiplier) String() string {
	return fmt.Sprintf("[*%d]", o.value)
}

func (o *multiplier) Name() string {
	return "multiplier"
}

// replacer
type replacer struct {
	from int
	to   int
}

func (o *replacer) Do(in int) int {
	ss := strings.Split(strconv.Itoa(in), "")

	fs := strconv.Itoa(o.from)
	ts := strconv.Itoa(o.to)

	for i := range ss {
		if ss[i] == fs {
			ss[i] = ts
		}
	}

	return atoi(strings.Join(ss, ""))
}

func (o *replacer) String() string {
	return fmt.Sprintf("[%d->%d]", o.from, o.to)
}

func (o *replacer) Name() string {
	return "replacer"
}

// octal
type octal struct{}

func (o *octal) Do(in int) int {
	if in == 0 {
		return 0
	}

	i := 0
	x := in
	for x >= 8 {
		x /= 8
		i += 1
	}

	cur := in
	out := 0
	for i >= 0 {
		out *= 10
		pow := int(math.Pow(8, float64(i)))
		val := int(cur / pow)
		out += val
		cur = cur - (val * pow)
		i -= 1
	}

	return out
}

func (o *octal) String() string {
	return "[oct]"
}

func (o *octal) Name() string {
	return "octal"
}

// bksp
type bksp struct{}

func (o *bksp) Do(in int) int {
	return int(in / 10)
}

func (o *bksp) String() string {
	return "[bksp]"
}

func (o *bksp) Name() string {
	return "bksp"
}
