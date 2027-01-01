package metrics_test

import (
	"testing"

	"github.com/adrg/strutil/metrics"
	"github.com/stretchr/testify/require"
)

func TestSmithWatermanGotohNonPositiveScoring(t *testing.T) {
	s := metrics.NewSmithWatermanGotoh()

	s.Substitution = metrics.MatchMismatch{Match: 0, Mismatch: -1}
	require.Zero(t, s.Compare("cat", "cat"))
	require.Zero(t, s.Compare("cat", "cut"))
	require.Equal(t, 1.0, s.Compare("", ""))

	s.Substitution = metrics.MatchMismatch{Match: -1, Mismatch: -2}
	require.Zero(t, s.Compare("cat", "cat"))

	s.Substitution = metrics.MatchMismatch{Match: 1, Mismatch: -1}
	require.Equal(t, 1.0, s.Compare("cat", "cat"))
}
