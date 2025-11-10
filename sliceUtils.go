package sliceutils

func Reverse[T any](v []T) []T {

	for i, j := 0, len(v)-1; i < j; i, j = i+1, j-1 {

		v[i], v[j] = v[j], v[i]
	}
	return v

}

// split a large slice into batches with minimal allocation
func SplitIntoBatches[T any](s []T, batchSize int) [][]T {

	batches := make([][]T, 0, (len(s)+batchSize-1)/batchSize)

	for batchSize < len(s) {
		s, batches = s[batchSize:], append(batches, s[0:batchSize:batchSize])
	}
	batches = append(batches, s)

	return batches

}

func SlidingWindow[T any](size int, input []T) [][]T {
	if len(input) <= size {
		return [][]T{input}
	}

	r := make([][]T, 0, len(input)-size+1)

	for i, j := 0, size; j <= len(input); i, j = i+1, j+1 {
		r = append(r, input[i:j])
	}

	return r
}

func Pop[T any](s []T) (T, []T) {
	x, a := s[len(s)-1], s[:len(s)-1]

	return x, a
}
