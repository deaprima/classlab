package schedules

import (
	"fmt"
	"time"

	"classlab/api/internal/httpx"
	"classlab/api/internal/overlap"
	"classlab/api/internal/platform/clock"
)

const MaxOccurrences = 26

const dateLayout = "2006-01-02"

type Window = overlap.Window

func Occurrences(start, end time.Time, until string) ([]Window, *httpx.ErrorDetail) {
	first := Window{Start: start.UTC(), End: end.UTC()}
	if until == "" {
		return []Window{first}, nil
	}

	untilDay, err := time.ParseInLocation(dateLayout, until, clock.WIB)
	if err != nil {
		return nil, &httpx.ErrorDetail{Field: "repeat.until", Message: "repeat.until harus berformat YYYY-MM-DD."}
	}
	startWIB := clock.ToWIB(start)
	startDay := time.Date(startWIB.Year(), startWIB.Month(), startWIB.Day(), 0, 0, 0, 0, clock.WIB)
	if untilDay.Before(startDay) {
		return nil, &httpx.ErrorDetail{Field: "repeat.until", Message: "repeat.until tidak boleh sebelum tanggal mulai."}
	}

	// WIB has no DST, so adding whole days keeps the wall-clock time.
	var out []Window
	for k := 0; ; k++ {
		day := startDay.AddDate(0, 0, 7*k)
		if day.After(untilDay) {
			break
		}
		if len(out) == MaxOccurrences {
			return nil, &httpx.ErrorDetail{
				Field:   "repeat.until",
				Message: fmt.Sprintf("Jadwal berulang maksimal %d minggu.", MaxOccurrences),
			}
		}
		out = append(out, Window{
			Start: first.Start.AddDate(0, 0, 7*k),
			End:   first.End.AddDate(0, 0, 7*k),
		})
	}
	return out, nil
}
