package workouts

import (
	"fmt"
	"github.com/minor-industries/rtgraph/database/sqlite"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"math"
	"time"
)

func avg(values []sqlite.Sample) float64 {
	if len(values) == 0 {
		return math.NaN()
	}

	sum := 0.0
	count := 0
	for _, value := range values {
		sum += value.Value
		count++
	}

	return sum / float64(count)
}

const (
	maxCols         = 6
	intervalMinutes = 15
)

type MetricRow struct {
	Intervals []string
	Overall   string
}

type Row struct {
	Date    string
	Info    string
	Headers []string
	Data    []MetricRow
}

func GenerateData(
	orm *gorm.DB,
	ref string,
	paceMetric string,
) ([]Row, error) {
	var result []Row

	err := orm.AutoMigrate(&sqlite.Marker{})
	if err != nil {
		return nil, errors.Wrap(err, "migrate")
	}

	var markers []sqlite.Marker
	tx := orm.Where("ref = ?", ref).Order("timestamp asc").Find(&markers)
	if tx.Error != nil {
		return nil, errors.Wrap(tx.Error, "find")
	}

	if len(markers)%2 != 0 {
		return nil, errors.New("uneven number of markers")
	}

	for i, marker := range markers {
		switch i % 2 {
		case 0:
			if marker.Type != "b" {
				return nil, errors.New("expected b marker")
			}
		case 1:
			if marker.Type != "e" {
				return nil, errors.New("expected e marker")
			}
		}
	}

	// Read complete marker pairs newest first, keeping each begin before its end.
	for i := len(markers) - 2; i >= 0; i -= 2 {
		b := markers[i]
		e := markers[i+1]

		t0 := time.UnixMilli(b.Timestamp)
		t1 := time.UnixMilli(e.Timestamp)

		dt := t1.Sub(t0)

		row := Row{
			Info: fmt.Sprintf("%s · %dm %02ds", t0.Format("Jan 2, 2006 · 3:04 PM"), int(dt/time.Minute), int(dt/time.Second)%60),
			Date: t0.Format("2006-01-02"),
		}

		paceDecimals := 2
		if ref == "bike" {
			paceDecimals = 1
		}
		if err := computeIntervals(orm, &row, t0, t1, paceDecimals, paceMetric); err != nil {
			return nil, errors.Wrap(err, "compute interval")
		}
		if err := computeIntervals(orm, &row, t0, t1, 1, "heartrate"); err != nil {
			return nil, errors.Wrap(err, "compute interval")
		}

		for j := range row.Data[0].Intervals {
			row.Headers = append(row.Headers, fmt.Sprintf("%d–%d", j*intervalMinutes, (j+1)*intervalMinutes))
		}
		result = append(result, row)
	}

	return result, nil
}

func computeIntervals(
	orm *gorm.DB,
	row *Row,
	t0 time.Time,
	t1 time.Time,
	decimalPlaces int,
	metricName string,
) error {
	var values []sqlite.Sample
	tx := orm.Where(
		"series_id = ? and timestamp >= ? and timestamp < ?",
		sqlite.HashedID(metricName), t0.UnixMilli(), t1.UnixMilli(),
	).Order("timestamp asc").Find(&values)
	if tx.Error != nil {
		return errors.Wrap(tx.Error, "find")
	}

	row.Data = append(row.Data, summarize(values, t0, t1, decimalPlaces))
	return nil
}

// summarize expects all samples in [t0, t1), ordered by timestamp.
func summarize(values []sqlite.Sample, t0, t1 time.Time, decimalPlaces int) MetricRow {
	format := func(samples []sqlite.Sample) string {
		if len(samples) == 0 {
			return "—"
		}
		return fmt.Sprintf("%.*f", decimalPlaces, avg(samples))
	}

	metric := MetricRow{Overall: format(values)}
	for i := 0; i < maxCols && t0.Before(t1); i++ {
		end := t0.Add(time.Duration(i+1) * intervalMinutes * time.Minute)
		n := 0
		for n < len(values) && values[n].Timestamp < end.UnixMilli() {
			n++
		}
		metric.Intervals = append(metric.Intervals, format(values[:n]))
		values = values[n:]
		if !end.Before(t1) {
			break
		}
	}
	return metric
}
