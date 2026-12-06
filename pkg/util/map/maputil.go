package maputil

type Any interface {
	string | int | rune
}

func Values[T Any](m map[T]T) []T {
	var output []T
	for _, v := range m {
		output = append(output, v)
	}

	return output
}

func Append[T Any](m map[T][]T, key T, values ...T) map[T][]T {
	if _, ok := m[key]; ok {
		m[key] = append(m[key], values...)
	} else {
		m[key] = values
	}

	return m
}
