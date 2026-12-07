Functional Requirements:
- Interviewers should be able to mark their available time slots on given days.
- Candidates should be able to view the list of available slots for the next N days.
- Candidates should be able to book an available interview slot.
- The system should prevent double booking of the same slot by two candidates.
- Interviewers should be able to cancel or update their available slots.
- The system should handle concurrent booking attempts and ensure data consistency.


Phase 1
Clarifications:
- Interviewers can only update or cancel their available slots and not those which are already booked.
- We will always show the list of available slots for the next N days to candidates.
- Assuming candidate can book schedules only for the requried time gap meaining a if candidate needs 1 hour slot, but the interviewer has a 2 hour slot available, the candidate can only book the 1 hour slot


Phase 2
Entities:
- Interviewer (id, name, enail)
- Candidate (id, name, email)
- Slot (id, interviewer_id, candidate_id, date, start_time, end_time)
- Availability (id, interviewer_id, date, start_time, end_time)


Phase 3
Relationships:
- InterviewManager has Interviewer
- CandidateManager has Candidate
- AvailabilityManager has Availability


Phase 5
Public APIs: 
- AddInterviewer (name, email)
- AddCandidate (name, email)
- ShowAvailableSlots (day)
- BookSlot (candidate_id, interviewer_id, date, start_time, end_time)
- CancelSlot (interviewer_id, date, start_time, end_time)
- UpdateSlot (interviewer_id, date, start_time, end_time)
