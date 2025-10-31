package gcal

import (
	"context"
	"log"
	"net/http"

	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

func NewGCalService(client *http.Client) *calendar.Service {
	svc, err := calendar.NewService(context.Background(),
		option.WithHTTPClient(client),
		// TODO: Can remove Scopes here?
		option.WithScopes(
			calendar.CalendarReadonlyScope,
			calendar.CalendarEventsScope,
		))
	if err != nil {
		log.Fatalf("Unable to create Calendar service: %v", err)
	}

	return svc
}
