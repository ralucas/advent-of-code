package sort

type Value interface {
	~string | ~rune | ~byte | ~int | ~float32 | ~float64 | any
}

type Tuple[T Value] struct {
	Val    Value
	VecVal []Value
	Rank   int
}

type TupleComparator[T Value] func(a, b Tuple[T]) bool
type Comparator[T Value] func(a, b T) bool

func SortTuple[T Value](in []Tuple[T], cmp TupleComparator[T]) []Tuple[T] {
	qsortTuple(in, 0, len(in)-1, cmp)

	return in
}

func Sort[T Value](in []T, cmp Comparator[T]) []T {
	qsortWithComparator(in, 0, len(in)-1, cmp)

	return in
}

func QSort(vi []int) []int {
	vlen := len(vi)

	if vlen <= 1 {
		return vi
	}

	if vlen == 2 {
		if vi[0] > vi[1] {
			vi[1], vi[0] = vi[0], vi[1]
		}
		return vi
	}

	qsort(vi, 0, vlen-1)

	return vi
}

// Inplace running of quicksort
func qsort(vi []int, lower int, upper int) {
	if lower >= upper {
		return
	}

	pivot := upper

	i := lower - 1

	for j := lower; j < upper; j++ {
		if vi[j] < vi[pivot] {
			i += 1
			vi[i], vi[j] = vi[j], vi[i]
		}
	}

	i += 1
	vi[i], vi[upper] = vi[upper], vi[i]

	qsort(vi, lower, i-1)
	qsort(vi, i+1, upper)
}

func qsortWithComparator[T Value](in []T, lower int, upper int, cmp Comparator[T]) {
	if lower >= upper {
		return
	}

	pivot := upper

	i := lower - 1

	for j := lower; j < upper; j++ {
		if cmp(in[j], in[pivot]) {
			i += 1
			in[i], in[j] = in[j], in[i]
		}
	}

	i += 1
	in[i], in[upper] = in[upper], in[i]

	qsortWithComparator(in, lower, i-1, cmp)
	qsortWithComparator(in, i+1, upper, cmp)
}

func qsortTuple[T Value](in []Tuple[T], lower int, upper int, cmp TupleComparator[T]) {
	if lower >= upper {
		return
	}

	pivot := upper

	i := lower - 1

	for j := lower; j < upper; j++ {
		if cmp(in[j], in[pivot]) {
			i += 1
			in[i], in[j] = in[j], in[i]
		}
	}

	i += 1
	in[i], in[upper] = in[upper], in[i]

	qsortTuple(in, lower, i-1, cmp)
	qsortTuple(in, i+1, upper, cmp)
}

func MergeSort(vi []int) []int {
	vlen := len(vi)

	if vlen <= 1 {
		return vi
	}

	if vlen == 2 {
		if vi[0] > vi[1] {
			vi[1], vi[0] = vi[0], vi[1]
		}
		return vi
	}

	h := vlen / 2

	return merge(MergeSort(vi[:h]), MergeSort(vi[h:]))
}

func merge(via []int, vib []int) []int {
	if len(via) == 0 {
		return vib
	}

	if len(vib) == 0 {
		return via
	}

	if via[0] <= vib[0] {
		return append([]int{via[0]}, merge(via[1:], vib)...)
	}

	return append([]int{vib[0]}, merge(via, vib[1:])...)
}
