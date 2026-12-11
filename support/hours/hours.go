// Package hours works out when a rep's sequence emails may go out, from their business days, hours and timezone.
package hours

import (
	"fmt"
	"time"

	"app/models"
)

type Hours struct {
	location   *time.Location
	days       map[time.Weekday]bool
	start, end time.Duration
}

var weekdays = map[string]time.Weekday{
	"Mon": time.Monday, "Tue": time.Tuesday, "Wed": time.Wednesday, "Thu": time.Thursday,
	"Fri": time.Friday, "Sat": time.Saturday, "Sun": time.Sunday,
}

func For(user *models.User) (Hours, error) {
	location, err := time.LoadLocation(user.Timezone)
	if err != nil {
		return Hours{}, err
	}
	start, err := clock(user.BusinessStart)
	if err != nil {
		return Hours{}, err
	}
	end, err := clock(user.BusinessEnd)
	if err != nil {
		return Hours{}, err
	}
	days := map[time.Weekday]bool{}
	for _, day := range user.BusinessDays.V {
		days[weekdays[day]] = true
	}
	if len(days) == 0 || end <= start {
		return Hours{}, fmt.Errorf("hours: %s has no business hours", user.Email)
	}

	return Hours{location: location, days: days, start: start, end: end}, nil
}

func clock(value string) (time.Duration, error) {
	at, err := time.Parse("15:04", value)
	if err != nil {
		return 0, err
	}

	return time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute, nil
}

// DayStart is local midnight on t's day.
func (h Hours) DayStart(t time.Time) time.Time {
	local := t.In(h.location)

	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, h.location)
}

func (h Hours) Open(t time.Time) bool {
	day := h.DayStart(t)

	return h.days[day.Weekday()] && !t.Before(day.Add(h.start)) && t.Before(day.Add(h.end))
}

// Next is t when it's within business hours, or else when they next begin.
func (h Hours) Next(t time.Time) time.Time {
	if h.Open(t) {
		return t
	}
	day := h.DayStart(t)
	if h.days[day.Weekday()] && t.Before(day.Add(h.start)) {
		return day.Add(h.start)
	}

	return h.NextDay(t)
}

// NextDay is when business hours begin on the first business day after t's day.
func (h Hours) NextDay(t time.Time) time.Time {
	day := h.DayStart(t)
	for {
		day = time.Date(day.Year(), day.Month(), day.Day()+1, 0, 0, 0, 0, h.location)
		if h.days[day.Weekday()] {
			return day.Add(h.start)
		}
	}
}

// AddDays moves t forward n business days, keeping its local clock time.
func (h Hours) AddDays(t time.Time, n int) time.Time {
	local := t.In(h.location)
	for n > 0 {
		local = time.Date(local.Year(), local.Month(), local.Day()+1, local.Hour(), local.Minute(), local.Second(), 0, h.location)
		if h.days[local.Weekday()] {
			n--
		}
	}

	return local
}
