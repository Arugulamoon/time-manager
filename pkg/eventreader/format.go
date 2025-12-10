package eventreader

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"google.golang.org/api/calendar/v3"
)

const DATE_FORMAT = "Mon Jan _2"

func PrintUpcomingSchedule(upcomingSchedule *UpcomingSchedule) string {
	output := "Upcoming Schedule\n\n"
	output += PrintDailySchedule(upcomingSchedule.today)
	output += PrintDailySchedule(upcomingSchedule.tomorrow)
	output += PrintDailySchedule(upcomingSchedule.dayAfter)
	return output
}

func PrintDailySchedule(dailySchedule *DailySchedule) string {
	output := fmt.Sprintf("%s [%s]:\n",
		dailySchedule.title, dailySchedule.day.Format(DATE_FORMAT))

	for _, allDayEvent := range dailySchedule.allDayEvents {
		cal := ""
		if allDayEvent.Calendar.Description != "" {
			cal = fmt.Sprintf("%s: ", allDayEvent.Calendar.Description)
		}
		cal += allDayEvent.Calendar.Summary
		output += fmt.Sprintf("%s [%s]\n",
			allDayEvent.GCalEvent.Summary,
			cal)
	}

	for _, event := range dailySchedule.events {
		formattedEvent := formatEvent(&event)
		now := time.Now()
		if event.End.Before(now) {
			output += color.CyanString("\x1b[9m" + formattedEvent + "\x1b[0m")
			output += fmt.Sprintln()
		} else if event.Start.Before(now) && event.End.After(now) {
			output += color.GreenString(formattedEvent)
			output += fmt.Sprintln()
		} else {
			output += fmt.Sprintln(formattedEvent)
		}
	}

	output += fmt.Sprintln()

	return output
}

type formattedTime struct {
	hour, min, ampm string
}

func formatEvent(event *Event) string {
	cal := ""
	if event.Calendar.Description != "" {
		cal = fmt.Sprintf("%s: ", event.Calendar.Description)
	}
	cal += event.Calendar.Summary
	return fmt.Sprintf("%s %s [%s]",
		formatStartEndTimes(formatTime(event.Start), formatTime(event.End)),
		event.GCalEvent.Summary,
		cal)
}

func formatStartEndTimes(startTime, endTime formattedTime) string {
	startHour := startTime.hour
	startMin := fmt.Sprintf(":%s", startTime.min)
	startAMPM := startTime.ampm
	endHour := endTime.hour
	endMin := fmt.Sprintf(":%s", endTime.min)
	endAMPM := endTime.ampm

	if startMin == ":00" {
		startMin = ""
	}

	if startTime == endTime {
		return fmt.Sprintf("%s%s%s", startHour, startMin, startAMPM)
	}

	if endMin == ":00" {
		endMin = ""
	}

	if startAMPM == endAMPM {
		startAMPM = ""
	}

	return fmt.Sprintf("%s%s%s-%s%s%s",
		startHour, startMin, startAMPM,
		endHour, endMin, endAMPM)
}

func formatTime(dateTime time.Time) formattedTime {
	var hour, min, ampm string

	h, m, _ := dateTime.Clock()

	if h < 12 {
		ampm = "am"
	} else {
		ampm = "pm"
	}

	if h == 0 {
		hour = "12"
	} else if h > 12 {
		hour = fmt.Sprint(h - 12)
	} else {
		hour = fmt.Sprint(h)
	}

	if m == 0 {
		min = "00"
	} else {
		min = fmt.Sprint(m)
	}

	return formattedTime{hour, min, ampm}
}

func emptyDateTime(dt *calendar.EventDateTime) bool {
	if dt == nil || dt.DateTime == "" {
		return true
	}
	return false
}
