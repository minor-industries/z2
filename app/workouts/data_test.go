package workouts

import (
	"testing"
	"time"

	"github.com/minor-industries/rtgraph/database/sqlite"
	"github.com/stretchr/testify/require"
)

func TestSummarize(t *testing.T) {
	start := time.Unix(0, 0)
	sample := func(minute int, value float64) sqlite.Sample {
		return sqlite.Sample{
			Timestamp: start.Add(time.Duration(minute) * time.Minute).UnixMilli(),
			Value:     value,
		}
	}
	values := []sqlite.Sample{sample(0, 20), sample(10, 22), sample(15, 30)}
	partial := summarize(values, start, start.Add(17*time.Minute), 2)
	require.Equal(t, []string{"21.00", "30.00"}, partial.Intervals)
	require.Equal(t, "24.00", partial.Overall)

	values = append(values, sample(89, 28), sample(90, 45))
	long := summarize(values, start, start.Add(95*time.Minute), 1)
	require.Len(t, long.Intervals, 6)
	require.Equal(t, "—", long.Intervals[2])
	require.Equal(t, "28.0", long.Intervals[5])
	require.Equal(t, "29.0", long.Overall)
}
