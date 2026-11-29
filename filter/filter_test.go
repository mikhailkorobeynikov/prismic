package filter

import (
	"testing"
	"time"
)

func TestAtEscaping(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"simple", At("document.type", "page"), `[at(document.type,"page")]`},
		{"quotes", At("my.page.title", `say "hi"`), `[at(my.page.title,"say \"hi\"")]`},
		{"backslash", At("my.page.title", `a\b`), `[at(my.page.title,"a\\b")]`},
		{"unicode", At("my.page.title", "привет"), `[at(my.page.title,"привет")]`},
		{"int", At("my.page.count", 3), `[at(my.page.count,3)]`},
		{"float", At("my.page.price", 9.99), `[at(my.page.price,9.99)]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
}

func TestAtBool(t *testing.T) {
	if got, want := At("my.page.featured", true), `[at(my.page.featured,true)]`; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDocumentPathSugar(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"type", AtType("page"), `[at(document.type,"page")]`},
		{"id", AtID("abc"), `[at(document.id,"abc")]`},
		{"uid", AtUID("page", "home"), `[at(my.page.uid,"home")]`},
		{"tag", AtTag("featured"), `[at(document.tags,"featured")]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}
}

func TestInAnyFullTextNot(t *testing.T) {
	if got, want := In("document.id", []string{`a"b`, "c"}), `[in(document.id,["a\"b","c"])]`; got != want {
		t.Fatalf("In: got %q want %q", got, want)
	}
	if got, want := Any("document.tags", []string{"x", "y"}), `[any(document.tags,["x","y"])]`; got != want {
		t.Fatalf("Any: got %q want %q", got, want)
	}
	if got, want := FullText("document", "hello"), `[fulltext(document,"hello")]`; got != want {
		t.Fatalf("FullText: got %q want %q", got, want)
	}
	if got, want := Not("document.type", "page"), `[not(document.type,"page")]`; got != want {
		t.Fatalf("Not: got %q want %q", got, want)
	}
}

func TestHasMissingSimilarGeo(t *testing.T) {
	if got, want := Has("my.page.description"), `[has(my.page.description)]`; got != want {
		t.Fatalf("Has: %q", got)
	}
	if got, want := Missing("my.page.description"), `[missing(my.page.description)]`; got != want {
		t.Fatalf("Missing: %q", got)
	}
	if got, want := Similar(`WiU"34`, 10), `[similar("WiU\"34",10)]`; got != want {
		t.Fatalf("Similar: got %q want %q", got, want)
	}
	got := GeopointNear("my.restaurant.location", 9.656896299, -9.77508544, 10)
	want := `[geopoint.near(my.restaurant.location,9.656896299,-9.77508544,10)]`
	if got != want {
		t.Fatalf("GeopointNear: got %q want %q", got, want)
	}
}

func TestNumberFilters(t *testing.T) {
	if got, want := NumberLessThan("my.product.price", 9.99), `[number.lessThan(my.product.price,9.99)]`; got != want {
		t.Fatalf("NumberLessThan: %q", got)
	}
	if got, want := NumberGreaterThan("my.product.price", 9.99), `[number.greaterThan(my.product.price,9.99)]`; got != want {
		t.Fatalf("NumberGreaterThan: %q", got)
	}
	if got, want := NumberInRange("my.product.price", 10, 100), `[number.inRange(my.product.price,10,100)]`; got != want {
		t.Fatalf("NumberInRange: %q", got)
	}
}

func TestDateFilters(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"after", DateAfter("document.last_publication_date", "2020-01-01"), `[date.after(document.last_publication_date,"2020-01-01")]`},
		{"before", DateBefore("my.article.date", "2020-12-31"), `[date.before(my.article.date,"2020-12-31")]`},
		{"between", DateBetween("my.article.date", "2020-01-01", "2020-12-31"), `[date.between(my.article.date,"2020-01-01","2020-12-31")]`},
		{"day", DateDayOfMonth("my.article.date", 15), `[date.day-of-month(my.article.date,15)]`},
		{"dayAfter", DateDayOfMonthAfter("my.article.date", 15), `[date.day-of-month-after(my.article.date,15)]`},
		{"dayBefore", DateDayOfMonthBefore("my.article.date", 15), `[date.day-of-month-before(my.article.date,15)]`},
		{"weekday", DateDayOfWeek("my.article.date", "monday"), `[date.day-of-week(my.article.date,"monday")]`},
		{"weekdayNum", DateDayOfWeek("my.article.date", 1), `[date.day-of-week(my.article.date,1)]`},
		{"weekdayAfter", DateDayOfWeekAfter("my.article.date", "mon"), `[date.day-of-week-after(my.article.date,"mon")]`},
		{"weekdayBefore", DateDayOfWeekBefore("my.article.date", "friday"), `[date.day-of-week-before(my.article.date,"friday")]`},
		{"month", DateMonth("my.article.date", "May"), `[date.month(my.article.date,"May")]`},
		{"monthNum", DateMonth("my.article.date", 5), `[date.month(my.article.date,5)]`},
		{"monthAfter", DateMonthAfter("my.article.date", "may"), `[date.month-after(my.article.date,"may")]`},
		{"monthBefore", DateMonthBefore("my.article.date", 3), `[date.month-before(my.article.date,3)]`},
		{"year", DateYear("document.last_publication_date", 2020), `[date.year(document.last_publication_date,2020)]`},
		{"hour", DateHour("my.article.ts", 14), `[date.hour(my.article.ts,14)]`},
		{"hourAfter", DateHourAfter("my.article.ts", 14), `[date.hour-after(my.article.ts,14)]`},
		{"hourBefore", DateHourBefore("my.article.ts", 14), `[date.hour-before(my.article.ts,14)]`},
		{"epoch", DateAfter("document.first_publication_date", int64(1030545000000)), `[date.after(document.first_publication_date,1030545000000)]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q want %q", tt.got, tt.want)
			}
		})
	}

	tm := time.Date(2020, 5, 1, 0, 0, 0, 0, time.UTC)
	got := DateAfter("my.article.date", tm)
	want := `[date.after(my.article.date,"2020-05-01")]`
	if got != want {
		t.Fatalf("time.Time: got %q want %q", got, want)
	}
}
