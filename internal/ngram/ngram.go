package ngram

import "github.com/adrg/strutil/internal/mathutil"

// Count returns the n-gram count of the specified size for the
// provided term. An n-gram size of 1 is used if the provided size is
// less than or equal to 0.
func Count(runes []rune, size int) int {
	return mathutil.Max(len(runes)-(mathutil.Max(size, 1)-1), 0)
}

// Slice returns all the n-grams of the specified size for the provided term.
// The n-grams in the output slice are in the order in which they occur in the
// input term. An n-gram size of 1 is used if the provided size is less than
// or equal to 0.
func Slice(runes []rune, size int) []string {
	// Use an n-gram size of 1 if the provided size is invalid.
	size = mathutil.Max(size, 1)

	// Check if term length is too small.
	lenRunes := len(runes)
	if lenRunes == 0 || lenRunes < size {
		return nil
	}

	// Generate n-gram slice.
	limit := lenRunes - (size - 1)
	ngrams := make([]string, limit)

	for i, j := 0, 0; i < limit; i++ {
		ngrams[j] = string(runes[i : i+size])
		j++
	}

	return ngrams
}

// Map returns a map of all n-grams of the specified size for the provided
// term, along with their frequency. The function also returns the total
// number of n-grams, which is the sum of all the values in the output map.
// An n-gram size of 1 is used if the provided size is less than or equal to 0.
func Map(runes []rune, size int) (map[string]int, int) {
	// Use an n-gram size of 1 if the provided size is invalid.
	size = mathutil.Max(size, 1)

	// Check if term length is too small.
	lenRunes := len(runes)
	if lenRunes == 0 || lenRunes < size {
		return map[string]int{}, 0
	}

	// Generate n-gram map.
	limit := lenRunes - (size - 1)
	ngrams := make(map[string]int, limit)

	var ngramCount int
	for i := 0; i < limit; i++ {
		ngram := string(runes[i : i+size])
		count := ngrams[ngram]
		ngrams[ngram] = count + 1
		ngramCount++
	}

	return ngrams, ngramCount
}

// Intersection returns a map of the n-grams of the specified size found
// in both terms, along with their frequency. The function also returns the
// number of common n-grams (the sum of all the values in the output map),
// the total number of n-grams in the first term and the total number of
// n-grams in the second term. An n-gram size of 1 is used if the provided
// size is less than or equal to 0.
func Intersection(a, b []rune, size int) (map[string]int, int, int, int) {
	// Use an n-gram size of 1 if the provided size is invalid.
	size = mathutil.Max(size, 1)

	totalA, totalB := Count(a, size), Count(b, size)
	if totalA == 0 || totalB == 0 {
		return map[string]int{}, 0, totalA, totalB
	}

	// Index the shorter term, keeping the totals in the caller's order.
	if totalA > totalB {
		a, b = b, a
	}
	remaining, total := Map(a, size)
	commonNgrams := make(map[string]int, len(remaining))

	var intersection int
	for i := 0; i <= len(b)-size; i++ {
		ngram := string(b[i : i+size])
		if count := remaining[ngram]; count > 0 {
			remaining[ngram] = count - 1
			commonNgrams[ngram]++
			intersection++
			if intersection == total {
				break
			}
		}
	}

	return commonNgrams, intersection, totalA, totalB
}
