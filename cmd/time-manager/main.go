package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Arugulamoon/time-manager/pkg/eventreader"
	"github.com/Arugulamoon/time-manager/pkg/gcal"
	"github.com/Arugulamoon/time-manager/pkg/goog"
	"github.com/Arugulamoon/time-manager/pkg/terminal"
	"github.com/fatih/color"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
	}

	followCmd := flag.NewFlagSet("follow", flag.ExitOnError)
	var refreshFreq int
	followCmd.IntVar(&refreshFreq,
		"refresh",
		terminal.REFRESH_FREQUENCY,
		"Refresh every N seconds")

	client := goog.GetClient()

	gcalsvc := gcal.NewGCalService(client)
	eventLister := eventreader.NewEventLister(gcalsvc.Events)

	cals, err := gcalsvc.CalendarList.List().Do()
	if err != nil {
		log.Fatalf("Unable to retrieve user's calendars: %v", err)
	}

	// https://gobyexample.com/command-line-subcommands
	// https://gobyexample.com/command-line-flags
	cmd := os.Args[1]
	switch cmd {
	case "today":
		schedule := eventLister.TodaySchedule(cals.Items)
		output := eventreader.PrintDailySchedule(schedule)
		fmt.Print(output)
	case "tomorrow":
		schedule := eventLister.TomorrowSchedule(cals.Items)
		output := eventreader.PrintDailySchedule(schedule)
		fmt.Print(output)
	case "upcoming":
		schedule := eventLister.UpcomingSchedule(cals.Items)
		fmt.Print(eventreader.PrintUpcomingSchedule(schedule))
	case "follow":
		followCmd.Parse(os.Args[2:])
		for {
			schedule := eventLister.UpcomingSchedule(cals.Items)
			output := eventreader.PrintUpcomingSchedule(schedule)
			terminal.Print(output, refreshFreq)
		}
	default:
		color.Red("unrecognized command")
		fmt.Println()
		printHelp()
	}
}

// http://docopt.org
func printHelp() {
	fmt.Println("Google Calendar")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gcal today")
	fmt.Println("  gcal tomorrow")
	fmt.Println("  gcal upcoming")
	os.Exit(0)
}
