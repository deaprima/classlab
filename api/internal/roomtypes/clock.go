package roomtypes

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

const MinutesPerSlot = 30

const minutesPerDay = 24 * 60

func ParseClock(v string) (int, bool) {
	hh, mm, ok := strings.Cut(v, ":")
	if !ok || len(hh) != 2 || len(mm) != 2 {
		return 0, false
	}
	h, errH := strconv.Atoi(hh)
	m, errM := strconv.Atoi(mm)
	if errH != nil || errM != nil || h < 0 || h > 24 || m < 0 || m > 59 || (h == 24 && m != 0) {
		return 0, false
	}
	return h*60 + m, true
}

func FormatClock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

func PGTime(minutes int) pgtype.Time {
	return pgtype.Time{Microseconds: int64(minutes) * int64(time.Minute/time.Microsecond), Valid: true}
}

func MinutesOf(t pgtype.Time) (int, bool) {
	if !t.Valid {
		return 0, false
	}
	return minutesOfDay(t.Microseconds), true
}

func ValidHours(open, close int) bool {
	return open >= 0 && close <= minutesPerDay && open < close &&
		open%MinutesPerSlot == 0 && close%MinutesPerSlot == 0
}
