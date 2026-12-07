package feesgenerator

import "time"

type FeesGenerator struct {
	StaticRate float64
	HourlyRate float64
}

func NewFeesGenerator(staticRate, hourlyRate float64) *FeesGenerator {
	return &FeesGenerator{
		StaticRate: staticRate,
		HourlyRate: hourlyRate,
	}
}

func (fg *FeesGenerator) CalculateFees(startTime, endTime time.Time) float64 {
	duration := endTime.Sub(startTime).Hours()
	return fg.StaticRate + fg.HourlyRate*duration
}