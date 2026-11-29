package field

import (
	"encoding/json"
	"testing"
)

func TestTimestampNull(t *testing.T) {
	var ts Timestamp
	if err := json.Unmarshal([]byte("null"), &ts); err != nil {
		t.Fatal(err)
	}
	if !ts.IsZero() {
		t.Fatalf("expected zero, got %v", ts.Time())
	}
}

func TestTimestampParse(t *testing.T) {
	var ts Timestamp
	if err := json.Unmarshal([]byte(`"2024-01-15T10:30:00+0000"`), &ts); err != nil {
		t.Fatal(err)
	}
	if ts.IsZero() {
		t.Fatal("expected non-zero")
	}
	b, err := json.Marshal(ts)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) == "null" {
		t.Fatal("marshal should not be null")
	}
}

func TestDateNullAndParse(t *testing.T) {
	var d Date
	if err := json.Unmarshal([]byte("null"), &d); err != nil {
		t.Fatal(err)
	}
	if !d.IsZero() {
		t.Fatal("expected zero date")
	}
	if err := json.Unmarshal([]byte(`"2024-06-01"`), &d); err != nil {
		t.Fatal(err)
	}
	if d.Time().Day() != 1 || d.Time().Month() != 6 {
		t.Fatalf("unexpected date: %v", d.Time())
	}
}

func TestAsTime(t *testing.T) {
	if _, ok := (Date{}).AsTime(); ok {
		t.Fatal("empty date")
	}
	if _, ok := (Timestamp{}).AsTime(); ok {
		t.Fatal("empty timestamp")
	}
	var d Date
	if err := json.Unmarshal([]byte(`"2024-06-01"`), &d); err != nil {
		t.Fatal(err)
	}
	tt, ok := d.AsTime()
	if !ok || tt.Day() != 1 || tt.Month() != 6 {
		t.Fatalf("date AsTime: %v ok=%v", tt, ok)
	}
	var ts Timestamp
	if err := json.Unmarshal([]byte(`"2024-01-15T10:30:00+0000"`), &ts); err != nil {
		t.Fatal(err)
	}
	tt, ok = ts.AsTime()
	if !ok || tt.IsZero() {
		t.Fatalf("timestamp AsTime: %v ok=%v", tt, ok)
	}
}
