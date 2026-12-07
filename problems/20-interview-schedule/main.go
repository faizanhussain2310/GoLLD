package main

import (
	"encoding/json"
	"fmt"
)

func pretty(v any) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}

func main() {
	interviewSchedular := NewInterviewScheduleImpl()

	interviewer1 := interviewSchedular.AddInterviewer("Faizan", "faizan@gmail.com")
	interviewer2 := interviewSchedular.AddInterviewer("Mithilesh", "mithilesh@gmail.com")

	candidate1 := interviewSchedular.AddCandidate("Naman", "naman@gmail.com")
	candidate2 := interviewSchedular.AddCandidate("Aryan", "aryan@gmail.com")

	availabilityOfInterviewer1WithId1, err := interviewSchedular.AddAvailability(interviewer1, "2026-10-08", "10:00", "11:00")
	if err != nil {
		fmt.Println(err)
	}
	availabilityOfInterviewer1WithId2, err := interviewSchedular.AddAvailability(interviewer1, "2026-10-10", "12:00", "13:00")
	if err != nil {
		fmt.Println(err)
	}
	_, err = interviewSchedular.AddAvailability(interviewer2, "2026-10-08", "10:00", "11:00")
	if err != nil {
		fmt.Println(err)
	}
	_, err = interviewSchedular.AddAvailability(interviewer2, "2026-10-10", "12:00", "13:00")
	if err != nil {
		fmt.Println(err)
	}

	slots, err := interviewSchedular.ShowAvailableSlots("2026-10-08", 2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(pretty(slots))

	slots, err = interviewSchedular.ShowAvailableSlots("2026-10-08", 3)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(pretty(slots))

	bookSlot1, err := interviewSchedular.BookSlot(availabilityOfInterviewer1WithId1, candidate1)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(bookSlot1)

	bookSlot2, err := interviewSchedular.BookSlot(availabilityOfInterviewer1WithId2, candidate2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(bookSlot2)

	slots, err = interviewSchedular.ShowAvailableSlots("2026-10-08", 3)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(pretty(slots))

	// validation checks: bad inputs must be rejected, not silently stored
	if _, err := interviewSchedular.AddAvailability(interviewer1, "2026-10-8", "10:00", "11:00"); err != ErrInvalidDate {
		panic("expected ErrInvalidDate for non-padded date")
	}
	if _, err := interviewSchedular.AddAvailability(interviewer1, "2026-10-08", "25:00", "11:00"); err != ErrInvalidTime {
		panic("expected ErrInvalidTime for 25:00")
	}
	if _, err := interviewSchedular.AddAvailability(interviewer1, "2026-10-08", "12:00", "11:00"); err != ErrInvalidTimeRange {
		panic("expected ErrInvalidTimeRange for end before start")
	}
	fmt.Println("validation checks passed")
}