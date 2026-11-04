package models

// TimetableEntry is one period in a class timetable.
type TimetableEntry struct {
	ID          int    `json:"id"`
	DayOfWeek   string `json:"day_of_week"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	SubjectName string `json:"subject_name"`
}

// AddTimetableInput is the data needed to add a period.
type AddTimetableInput struct {
	ClassID   int
	SubjectID int
	DayOfWeek string
	StartTime string
	EndTime   string
}
