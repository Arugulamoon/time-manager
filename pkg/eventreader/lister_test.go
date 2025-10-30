package eventreader

import (
	"testing"
	"time"

	"google.golang.org/api/calendar/v3"
)

func TestSortTimes(t *testing.T) {
	type test struct {
		events []Event
		want   []Event
	}

	tests := []test{
		{ // Maintain order
			events: []Event{
				event("Event 1", 0, 0, 1, 0),
				event("Event 2", 1, 0, 2, 0),
				event("Event 3", 2, 0, 3, 0),
			},
			want: []Event{
				event("Event 1", 0, 0, 1, 0),
				event("Event 2", 1, 0, 2, 0),
				event("Event 3", 2, 0, 3, 0),
			},
		},
		{
			events: []Event{
				event("Event 1", 2, 0, 3, 0),
				event("Event 3", 3, 0, 4, 0),
				event("Event 2", 3, 0, 3, 30),
			},
			want: []Event{
				event("Event 1", 2, 0, 3, 0),
				event("Event 2", 3, 0, 3, 30),
				event("Event 3", 3, 0, 4, 0),
			},
		},
	}

	for _, tc := range tests {
		sortTimes(tc.events)
		if eventsEqual(tc.events, tc.want) {
			t.Fatalf("got %#v; want %#v", tc.events, tc.want)
		}
	}
}

func TestOffsetBeginningOfDay(t *testing.T) {
	type test struct {
		time, want time.Time
	}

	tests := []test{
		{ // midnight = yesterday
			dateTime(2023, time.August, 2, 0, 0),
			dateTime(2023, time.August, 1, DAY_START_HOUR, 0),
		},
		{ // 2:45am = yesterday
			dateTime(2023, time.August, 2, 2, 45),
			dateTime(2023, time.August, 1, DAY_START_HOUR, 0),
		},
		{ // 4am = today
			dateTime(2023, time.August, 2, 4, 0),
			dateTime(2023, time.August, 2, DAY_START_HOUR, 0),
		},
		{ // 6am = today
			dateTime(2023, time.August, 2, 6, 0),
			dateTime(2023, time.August, 2, DAY_START_HOUR, 0),
		},
		{ // 12:45pm = today
			dateTime(2023, time.August, 2, 12, 45),
			dateTime(2023, time.August, 2, DAY_START_HOUR, 0),
		},
		{ // 4:45pm = today
			dateTime(2023, time.August, 2, 16, 45),
			dateTime(2023, time.August, 2, DAY_START_HOUR, 0),
		},
	}

	for _, tc := range tests {
		got := offsetBeginningOfDay(tc.time)
		if got != tc.want {
			t.Fatalf("got %#v; want %#v", got, tc.want)
		}
	}
}

func dateTime(year int, month time.Month, day, hour, min int) time.Time {
	return time.Date(year, month, day, hour, min, 0, 0, time.Local)
}

func event(summary string, startHour, startMin, endHour, endMin int) Event {
	return Event{
		GCalEvent: &calendar.Event{Summary: summary},
		Start:     hourMinTime(startHour, startMin),
		End:       hourMinTime(endHour, endMin),
	}
}

func eventsEqual(a, b []Event) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if eventEqual(v, b[i]) {
			return false
		}
	}
	return true
}

func eventEqual(a, b Event) bool {
	return a.GCalEvent.Summary == b.GCalEvent.Summary
}
