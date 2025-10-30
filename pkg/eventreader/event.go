package eventreader

import (
	"log"
	"time"

	"google.golang.org/api/calendar/v3"
)

type AllDayEvent struct {
	Calendar  *calendar.CalendarListEntry
	GCalEvent *calendar.Event
}

type Event struct {
	Calendar   *calendar.CalendarListEntry
	GCalEvent  *calendar.Event
	Start, End time.Time
}

func NewEvent(calendar *calendar.CalendarListEntry, gcalEvent *calendar.Event) Event {
	start, err := time.Parse(time.RFC3339, gcalEvent.Start.DateTime)
	if err != nil {
		log.Fatal(err)
	}
	end, err := time.Parse(time.RFC3339, gcalEvent.End.DateTime)
	if err != nil {
		log.Fatal(err)
	}
	return Event{
		Calendar:  calendar,
		GCalEvent: gcalEvent,
		Start:     start,
		End:       end,
	}
}
