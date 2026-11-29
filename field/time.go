package field

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Timestamp is a Prismic date-time field (null-safe).
type Timestamp time.Time

// UnmarshalJSON parses Prismic timestamp layouts, treating null as zero.
func (t *Timestamp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*t = Timestamp{}
		return nil
	}

	s := strings.Trim(string(b), `"`)
	if s == "" {
		*t = Timestamp{}
		return nil
	}

	layouts := []string{
		"2006-01-02T15:04:05-0700",
		"2006-01-02T15:04:05Z",
		time.RFC3339,
		time.RFC3339Nano,
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, s); err == nil {
			*t = Timestamp(parsed)
			return nil
		}
	}
	return fmt.Errorf("field: invalid timestamp %q", s)
}

// MarshalJSON encodes the timestamp as RFC3339, or null if zero.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	tt := time.Time(t)
	if tt.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(tt.Format(time.RFC3339))
}

// Time returns the underlying time.Time.
func (t Timestamp) Time() time.Time {
	return time.Time(t)
}

// IsZero reports whether the timestamp is the zero time.
func (t Timestamp) IsZero() bool {
	return time.Time(t).IsZero()
}

// AsTime returns the underlying time and true when the timestamp is filled.
// Mirrors @prismicio/client asDate for timestamp fields.
func (t Timestamp) AsTime() (time.Time, bool) {
	if t.IsZero() {
		return time.Time{}, false
	}
	return t.Time(), true
}

// Date is a Prismic date field (YYYY-MM-DD), null-safe.
type Date time.Time

// UnmarshalJSON parses a date, treating null as zero.
func (d *Date) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*d = Date{}
		return nil
	}
	s := strings.Trim(string(b), `"`)
	if s == "" {
		*d = Date{}
		return nil
	}
	parsed, err := time.Parse("2006-01-02", s)
	if err != nil {
		// allow full timestamps truncated to date
		if ts, err2 := time.Parse(time.RFC3339, s); err2 == nil {
			*d = Date(time.Date(ts.Year(), ts.Month(), ts.Day(), 0, 0, 0, 0, time.UTC))
			return nil
		}
		return fmt.Errorf("field: invalid date %q", s)
	}
	*d = Date(parsed)
	return nil
}

// MarshalJSON encodes the date as YYYY-MM-DD, or null if zero.
func (d Date) MarshalJSON() ([]byte, error) {
	tt := time.Time(d)
	if tt.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(tt.Format("2006-01-02"))
}

// Time returns the underlying time.Time.
func (d Date) Time() time.Time {
	return time.Time(d)
}

// IsZero reports whether the date is zero.
func (d Date) IsZero() bool {
	return time.Time(d).IsZero()
}

// AsTime returns the underlying time and true when the date is filled.
// Mirrors @prismicio/client asDate for date fields.
func (d Date) AsTime() (time.Time, bool) {
	if d.IsZero() {
		return time.Time{}, false
	}
	return d.Time(), true
}
