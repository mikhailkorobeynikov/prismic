// Package filter builds Prismic Content API predicate strings for the q parameter.
//
// Pass the returned strings via prismic.Query.Filters or Query.WithFilters.
package filter

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Value is a supported filter literal type for at/not/any.
type Value interface {
	int | float64 | string | bool | []string
}

// At builds an at() predicate.
func At[T Value](path string, value T) string {
	return call("at", path, value)
}

// AtType is At("document.type", typ).
func AtType(typ string) string {
	return At("document.type", typ)
}

// AtID is At("document.id", id).
func AtID(id string) string {
	return At("document.id", id)
}

// AtUID is At("my.<typ>.uid", uid).
func AtUID(typ, uid string) string {
	return At("my."+typ+".uid", uid)
}

// AtTag is At("document.tags", tag).
func AtTag(tag string) string {
	return At("document.tags", tag)
}

// Not builds a not() predicate.
func Not[T Value](path string, value T) string {
	return call("not", path, value)
}

// Any builds an any() predicate.
func Any[T Value](path string, value T) string {
	return call("any", path, value)
}

// In builds an in() predicate.
func In(path string, value []string) string {
	return call("in", path, value)
}

// FullText builds a fulltext() predicate.
func FullText(path string, value string) string {
	return call("fulltext", path, value)
}

// Has builds a has(path) predicate.
func Has(path string) string {
	return call("has", path)
}

// Missing builds a missing(path) predicate.
func Missing(path string) string {
	return call("missing", path)
}

// Similar builds a similar(id, specificity) predicate.
func Similar(id string, specificity int) string {
	return predicate("similar", encodeValue(id), encodeValue(specificity))
}

// GeopointNear builds a geopoint.near(path, lat, lng, radiusKm) predicate.
func GeopointNear(path string, lat, lng, radiusKm float64) string {
	return call("geopoint.near", path, lat, lng, radiusKm)
}

// NumberLessThan builds a number.lessThan(path, value) predicate.
func NumberLessThan(path string, value float64) string {
	return call("number.lessThan", path, value)
}

// NumberGreaterThan builds a number.greaterThan(path, value) predicate.
func NumberGreaterThan(path string, value float64) string {
	return call("number.greaterThan", path, value)
}

// NumberInRange builds a number.inRange(path, lower, upper) predicate.
func NumberInRange(path string, lower, upper float64) string {
	return call("number.inRange", path, lower, upper)
}

// DateValue is accepted by date comparison filters: ISO string, time.Time, or epoch ms.
type DateValue interface {
	~string | time.Time | ~int64
}

// DateAfter builds a date.after(path, date) predicate.
func DateAfter[T DateValue](path string, date T) string {
	return call("date.after", path, date)
}

// DateBefore builds a date.before(path, date) predicate.
func DateBefore[T DateValue](path string, date T) string {
	return call("date.before", path, date)
}

// DateBetween builds a date.between(path, start, end) predicate.
func DateBetween[T DateValue](path string, start, end T) string {
	return call("date.between", path, start, end)
}

// DateDayOfMonth builds a date.day-of-month(path, day) predicate.
func DateDayOfMonth(path string, day int) string {
	return call("date.day-of-month", path, day)
}

// DateDayOfMonthAfter builds a date.day-of-month-after(path, day) predicate.
func DateDayOfMonthAfter(path string, day int) string {
	return call("date.day-of-month-after", path, day)
}

// DateDayOfMonthBefore builds a date.day-of-month-before(path, day) predicate.
func DateDayOfMonthBefore(path string, day int) string {
	return call("date.day-of-month-before", path, day)
}

// DateDayOfWeek builds a date.day-of-week(path, weekday) predicate.
// weekday may be a name ("monday"), abbreviation ("mon"), or number 1–7.
func DateDayOfWeek(path string, weekday any) string {
	return call("date.day-of-week", path, weekday)
}

// DateDayOfWeekAfter builds a date.day-of-week-after(path, weekday) predicate.
func DateDayOfWeekAfter(path string, weekday any) string {
	return call("date.day-of-week-after", path, weekday)
}

// DateDayOfWeekBefore builds a date.day-of-week-before(path, weekday) predicate.
func DateDayOfWeekBefore(path string, weekday any) string {
	return call("date.day-of-week-before", path, weekday)
}

// DateMonth builds a date.month(path, month) predicate.
func DateMonth(path string, month any) string {
	return call("date.month", path, month)
}

// DateMonthAfter builds a date.month-after(path, month) predicate.
func DateMonthAfter(path string, month any) string {
	return call("date.month-after", path, month)
}

// DateMonthBefore builds a date.month-before(path, month) predicate.
func DateMonthBefore(path string, month any) string {
	return call("date.month-before", path, month)
}

// DateYear builds a date.year(path, year) predicate.
func DateYear(path string, year int) string {
	return call("date.year", path, year)
}

// DateHour builds a date.hour(path, hour) predicate (0–23).
func DateHour(path string, hour int) string {
	return call("date.hour", path, hour)
}

// DateHourAfter builds a date.hour-after(path, hour) predicate.
func DateHourAfter(path string, hour int) string {
	return call("date.hour-after", path, hour)
}

// DateHourBefore builds a date.hour-before(path, hour) predicate.
func DateHourBefore(path string, hour int) string {
	return call("date.hour-before", path, hour)
}

// call builds [rule(path,encodedValues...)]. The path is left unquoted (API field path).
func call(rule, path string, values ...any) string {
	args := make([]string, 0, 1+len(values))
	args = append(args, path)
	for _, v := range values {
		args = append(args, encodeValue(v))
	}
	return predicate(rule, args...)
}

func predicate(rule string, args ...string) string {
	return "[" + rule + "(" + strings.Join(args, ",") + ")]"
}

func encodeValue(value any) string {
	switch val := value.(type) {
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return formatFloat(val)
	case bool:
		return strconv.FormatBool(val)
	case []string:
		parts := make([]string, len(val))
		for i, s := range val {
			parts[i] = strconv.Quote(s)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case string:
		return strconv.Quote(val)
	case time.Time:
		return encodeDate(val)
	default:
		return strconv.Quote(fmt.Sprint(val))
	}
}

func encodeDate(v any) string {
	switch d := v.(type) {
	case string:
		return strconv.Quote(d)
	case time.Time:
		if d.Hour() == 0 && d.Minute() == 0 && d.Second() == 0 && d.Nanosecond() == 0 {
			return strconv.Quote(d.Format("2006-01-02"))
		}
		return strconv.Quote(d.Format("2006-01-02T15:04:05-0700"))
	case int64:
		return strconv.FormatInt(d, 10)
	default:
		return strconv.Quote(fmt.Sprint(v))
	}
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
