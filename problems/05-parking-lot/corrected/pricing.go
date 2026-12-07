package main

import (
	"fmt"
	"time"
)

// PricingStrategy defines how fees are calculated.
type PricingStrategy interface {
	Calculate(entry, exit time.Time) float64
}

// HourlyRate charges a fixed rate per hour (rounded up).
type HourlyRate struct {
	Rate float64
}

func (h *HourlyRate) Calculate(entry, exit time.Time) float64 {
	duration := exit.Sub(entry)
	hours := duration.Hours()
	if hours < 1 {
		hours = 1
	}
	return h.Rate * hours
}

// FlatRate charges a fixed amount regardless of duration.
type FlatRate struct {
	Amount float64
}

func (f *FlatRate) Calculate(_, _ time.Time) float64 {
	return f.Amount
}

// TieredRate charges different rates for the first and subsequent hours.
type TieredRate struct {
	FirstHour     float64
	AdditionalHour float64
}

func (t *TieredRate) Calculate(entry, exit time.Time) float64 {
	duration := exit.Sub(entry)
	hours := int(duration.Hours())
	if hours < 1 {
		hours = 1
	}
	if hours == 1 {
		return t.FirstHour
	}
	return t.FirstHour + t.AdditionalHour*float64(hours-1)
}

// Receipt represents the final bill on exit.
type Receipt struct {
	TicketID  string
	EnteredAt time.Time
	ExitedAt  time.Time
	Duration  time.Duration
	Amount    float64
}

func (r Receipt) String() string {
	return fmt.Sprintf(
		"Receipt[%.2f$ for %s (entered: %s, exited: %s)]",
		r.Amount,
		r.Duration.Truncate(time.Second),
		r.EnteredAt.Format("15:04:05"),
		r.ExitedAt.Format("15:04:05"),
	)
}
