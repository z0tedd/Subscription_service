package application

import (
	"time"
)

// Преобразовать time.Time → строка "MM-YYYY".
func formatMonthYear(t time.Time) string {
	return t.Format("01-2006")
}

// Преобразовать *time.Time → *string.
func formatMonthYearPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := formatMonthYear(*t)

	return &s
}
