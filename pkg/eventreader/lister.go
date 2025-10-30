package eventreader

import (
	"fmt"
	"log"
	"sort"
	"sync"
	"time"

	"google.golang.org/api/calendar/v3"
)

const DAY_START_HOUR = 4

type EventLister struct {
	service *calendar.EventsService
}

type DailySchedule struct {
	title        string
	day          time.Time
	allDayEvents []AllDayEvent
	events       []Event
}

func NewDailySchedule(title string, day time.Time) *DailySchedule {
	return &DailySchedule{
		title:        title,
		day:          day,
		allDayEvents: make([]AllDayEvent, 0),
		events:       make([]Event, 0),
	}
}

type UpcomingSchedule struct {
	today, tomorrow, dayAfter *DailySchedule
}

func NewEventLister(service *calendar.EventsService) *EventLister {
	return &EventLister{
		service,
	}
}

func (el *EventLister) TodaySchedule(cals []*calendar.CalendarListEntry) *DailySchedule {
	return el.DailySchedule("Today", time.Now(), cals)
}

func (el *EventLister) TomorrowSchedule(cals []*calendar.CalendarListEntry) *DailySchedule {
	return el.DailySchedule("Tomorrow", time.Now().AddDate(0, 0, 1), cals)
}

func (el *EventLister) DailySchedule(
	title string,
	day time.Time,
	cals []*calendar.CalendarListEntry,
) *DailySchedule {
	defer timeTrack(time.Now(), "Fetching events")

	sched := NewDailySchedule(title, day)

	var wg sync.WaitGroup
	// TODO: Handle errors from fetching (possibly from token expired?)
	for _, cal := range cals {
		el.fetchCalendar(cal, sched, &wg)
	}
	wg.Wait()

	sortTimes(sched.events)

	return sched
}

func (el *EventLister) UpcomingSchedule(
	cals []*calendar.CalendarListEntry,
) *UpcomingSchedule {
	defer timeTrack(time.Now(), "Fetching events")

	sched := &UpcomingSchedule{
		today:    NewDailySchedule("Today", time.Now()),
		tomorrow: NewDailySchedule("Tomorrow", time.Now().AddDate(0, 0, 1)),
		dayAfter: NewDailySchedule("Day After", time.Now().AddDate(0, 0, 2)),
	}

	var wg sync.WaitGroup
	// TODO: Handle errors from fetching (possibly from token expired?)
	for _, cal := range cals {
		el.fetchCalendar(cal, sched.today, &wg)
		el.fetchCalendar(cal, sched.tomorrow, &wg)
		el.fetchCalendar(cal, sched.dayAfter, &wg)
	}
	wg.Wait()

	sortTimes(sched.today.events)
	sortTimes(sched.tomorrow.events)
	sortTimes(sched.dayAfter.events)

	return sched
}

func (el *EventLister) fetchCalendar(
	cal *calendar.CalendarListEntry,
	sched *DailySchedule,
	wg *sync.WaitGroup,
) {
	wg.Add(2)
	go func() {
		defer wg.Done()
		el.fetchAllDayEvents(cal, sched)
	}()

	go func() {
		defer wg.Done()
		el.fetchEvents(cal, sched)
	}()
}

func (el *EventLister) fetchAllDayEvents(
	cal *calendar.CalendarListEntry,
	sched *DailySchedule,
) {
	dayStart := beginningOfDay(sched.day)
	eventLister := el.service.List(cal.Id).
		TimeMin(dayStart.Format(time.RFC3339)).
		TimeMax(dayStart.AddDate(0, 0, 1).Format(time.RFC3339)).
		SingleEvents(true)
	gcalEvents, err := eventLister.Do()
	if err != nil {
		log.Fatal(err)
	}

	for _, gcalEvent := range gcalEvents.Items {
		if emptyDateTime(gcalEvent.Start) && emptyDateTime(gcalEvent.End) {
			sched.allDayEvents = append(sched.allDayEvents,
				AllDayEvent{Calendar: cal, GCalEvent: gcalEvent})
		}
	}
}

func (el *EventLister) fetchEvents(
	cal *calendar.CalendarListEntry,
	sched *DailySchedule,
) {
	eventLister := el.service.List(cal.Id).
		TimeMin(offsetBeginningOfDay(sched.day).Format(time.RFC3339)).
		TimeMax(offsetBeginningOfDay(sched.day.Add(time.Hour * 24)).Format(time.RFC3339)).
		SingleEvents(true)
	gcalEvents, err := eventLister.Do()
	if err != nil {
		log.Fatal(err)
	}

	for _, gcalEvent := range gcalEvents.Items {
		if !emptyDateTime(gcalEvent.Start) && !emptyDateTime(gcalEvent.End) {
			sched.events = append(sched.events, NewEvent(cal, gcalEvent))
		}
	}
}

// https://www.linkedin.com/pulse/golang-sorting-slice-given-struct-multiple-fields-tiago-melo
func sortTimes(events []Event) {
	sort.Slice(events, func(i, j int) bool {
		sortedByStartDate := events[i].Start.Before(events[j].Start)

		if events[i].Start.Equal(events[j].Start) {
			return events[i].End.Before(events[j].End)
		}
		return sortedByStartDate
	})
}

func beginningOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

func offsetBeginningOfDay(t time.Time) time.Time {
	day := t.Day()
	if t.Hour() < DAY_START_HOUR {
		day -= 1
	}
	return time.Date(t.Year(), t.Month(), day, DAY_START_HOUR, 0, 0, 0, t.Location())
}

func timeTrack(start time.Time, name string) {
	elapsed := time.Since(start)
	fmt.Printf("%s took %s\n", name, elapsed)
}
