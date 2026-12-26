package metrics

import (
	"strings"

	"github.com/adrg/strutil/internal/mathutil"
)

// Levenshtein represents the Levenshtein metric for measuring the similarity
// between sequences.
//
// For more information see https://en.wikipedia.org/wiki/Levenshtein_distance.
type Levenshtein struct {
	// CaseSensitive specifies if the string comparison is case sensitive.
	CaseSensitive bool

	// InsertCost represents the Levenshtein cost of a character insertion.
	InsertCost int

	// InsertCost represents the Levenshtein cost of a character deletion.
	DeleteCost int

	// InsertCost represents the Levenshtein cost of a character substitution.
	ReplaceCost int
}

// NewLevenshtein returns a new Levenshtein string metric.
//
// Default options:
//
//	CaseSensitive: true
//	InsertCost: 1
//	DeleteCost: 1
//	ReplaceCost: 1
func NewLevenshtein() *Levenshtein {
	return &Levenshtein{
		CaseSensitive: true,
		InsertCost:    1,
		DeleteCost:    1,
		ReplaceCost:   1,
	}
}

// Compare returns the Levenshtein similarity of a and b. The returned
// similarity is a number between 0 and 1. Larger similarity numbers indicate
// closer matches. The distance is normalized by the maximum possible weighted
// edit distance for the configured costs, so the result stays within [0, 1]
// for any non-negative costs.
func (m *Levenshtein) Compare(a, b string) float64 {
	distance, maxDist := m.distance(a, b)
	if maxDist == 0 {
		// Degenerate case: both strings empty, or every relevant cost is
		// zero so all pairs have distance 0.
		return 1
	}
	return 1 - float64(distance)/float64(maxDist)
}

// Distance returns the Levenshtein distance between a and b. Lower distances
// indicate closer matches. A distance of 0 means the strings are identical.
func (m *Levenshtein) Distance(a, b string) int {
	distance, _ := m.distance(a, b)
	return distance
}

func (m *Levenshtein) distance(a, b string) (int, int) {
	// Lower terms if case insensitive comparison is specified.
	if !m.CaseSensitive {
		a = strings.ToLower(a)
		b = strings.ToLower(b)
	}
	runesA, runesB := []rune(a), []rune(b)

	// Check if both terms are empty.
	lenA, lenB := len(runesA), len(runesB)
	if lenA == 0 && lenB == 0 {
		return 0, 0
	}

	// Check if one of the terms is empty. The maximum distance equals the
	// cost of inserting or deleting every rune of the non-empty term.
	if lenA == 0 {
		return m.InsertCost * lenB, m.InsertCost * lenB
	}
	if lenB == 0 {
		return m.DeleteCost * lenA, m.DeleteCost * lenA
	}

	// Initialize cost slice.
	// The first column represents transforming the empty prefix of a into the
	// first i+1 characters of b, which costs (i+1) insertions, so the border
	// base case must be weighted by the insertion cost.
	prevCol := make([]int, lenB+1)
	for i := 0; i <= lenB; i++ {
		prevCol[i] = i * m.InsertCost
	}

	// Calculate distance.
	// col[0] represents transforming the first i+1 characters of a into the
	// empty prefix of b, which costs (i+1) deletions, so the border base case
	// must be weighted by the deletion cost.
	col := make([]int, lenB+1)
	for i := 0; i < lenA; i++ {
		col[0] = (i + 1) * m.DeleteCost
		for j := 0; j < lenB; j++ {
			delCost := prevCol[j+1] + m.DeleteCost
			insCost := col[j] + m.InsertCost

			subCost := prevCol[j]
			if runesA[i] != runesB[j] {
				subCost += m.ReplaceCost
			}

			col[j+1] = mathutil.Min(delCost, insCost, subCost)
		}

		col, prevCol = prevCol, col
	}

	return prevCol[lenB], m.maxDistance(lenA, lenB)
}

// maxDistance returns an upper bound on the weighted edit distance between
// strings of lenA and lenB runes: the cheaper of deleting all of a and
// inserting all of b, or substituting the shorter string's runes and
// deleting/inserting the length difference. The DP distance never exceeds
// this bound, so Compare stays within [0, 1]. With unit costs it equals
// max(lenA, lenB), matching the previous normalization.
func (m *Levenshtein) maxDistance(lenA, lenB int) int {
	maxDist := lenA*m.DeleteCost + lenB*m.InsertCost
	if lenA >= lenB {
		maxDist = mathutil.Min(maxDist, lenB*m.ReplaceCost+(lenA-lenB)*m.DeleteCost)
	} else {
		maxDist = mathutil.Min(maxDist, lenA*m.ReplaceCost+(lenB-lenA)*m.InsertCost)
	}
	return maxDist
}
