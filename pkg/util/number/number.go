package number

import (
	"strconv"
)

func Atoi(s string) int {
	val, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return val
}
