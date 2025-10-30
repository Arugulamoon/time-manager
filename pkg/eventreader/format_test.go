package eventreader

import (
	"testing"
	"time"

	"google.golang.org/api/calendar/v3"
)

// TODO: Add in error case tests (ie remove log.Fatals)

func TestFormatEvent(t *testing.T) {
	type test struct {
		event *Event
		want  string
	}

	tests := []test{
		{&Event{GCalEvent: &calendar.Event{Summary: "No Times"}}, "No Times"},
		{
			&Event{
				GCalEvent: &calendar.Event{
					Summary: "Empty Times",
					Start:   &calendar.EventDateTime{},
					End:     &calendar.EventDateTime{},
				},
			}, "Empty Times",
		},
		{
			&Event{
				Calendar: &calendar.CalendarListEntry{Summary: "Primary"},
				GCalEvent: &calendar.Event{
					Summary: "With Times",
					Start: &calendar.EventDateTime{
						DateTime: "2023-08-02T08:00:00Z",
					},
					End: &calendar.EventDateTime{
						DateTime: "2023-08-02T10:00:00Z",
					},
				},
				Start: hourMinTime(8, 0),
				End:   hourMinTime(10, 0),
			}, "8-10am With Times [Primary]",
		},
	}

	for _, tc := range tests {
		got := formatEvent(tc.event)
		if got != tc.want {
			t.Fatalf("got %s; want %s", got, tc.want)
		}
	}
}

func TestFormatStartEndTimes(t *testing.T) {
	type test struct {
		start, end formattedTime
		want       string
	}

	tests := []test{
		{formattedTime{"8", "00", "am"}, formattedTime{"8", "00", "am"}, "8am"},
		{formattedTime{"8", "00", "am"}, formattedTime{"10", "00", "am"}, "8-10am"},
		{formattedTime{"8", "00", "am"}, formattedTime{"2", "00", "pm"}, "8am-2pm"},
		{formattedTime{"11", "30", "pm"}, formattedTime{"12", "30", "am"}, "11:30pm-12:30am"},
	}

	for _, tc := range tests {
		got := formatStartEndTimes(tc.start, tc.end)
		if got != tc.want {
			t.Fatalf("got %s; want %s", got, tc.want)
		}
	}
}

func TestFormatTime(t *testing.T) {
	type test struct {
		time time.Time
		want formattedTime
	}

	tests := []test{
		{time: hourMinTime(0, 0), want: formattedTime{"12", "00", "am"}},
		{time: hourMinTime(8, 0), want: formattedTime{"8", "00", "am"}},
		{time: hourMinTime(12, 0), want: formattedTime{"12", "00", "pm"}},
		{time: hourMinTime(14, 13), want: formattedTime{"2", "13", "pm"}},
		{time: hourMinTime(24, 0), want: formattedTime{"12", "00", "am"}},
		{time: hourMinTime(24, 30), want: formattedTime{"12", "30", "am"}},
	}

	for _, tc := range tests {
		got := formatTime(tc.time)
		if got != tc.want {
			t.Fatalf("got %#v; want %#v", got, tc.want)
		}
	}
}

func hourMinTime(hour, min int) time.Time {
	return time.Date(2023, time.August, 2, hour, min, 0, 0, time.Local)
}
