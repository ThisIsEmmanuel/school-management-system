package models

// The three attendance statuses.
const (
	StatusPresent = "present"
	StatusAbsent  = "absent"
	StatusLate    = "late"
)

// ValidAttendanceStatus reports whether status is allowed.
func ValidAttendanceStatus(status string) bool {
	return status == StatusPresent || status == StatusAbsent || status == StatusLate
}

// ClassAttendance is one student's attendance in a class on one day.
type ClassAttendance struct {
	ID        int    `json:"id"`
	Status    string `json:"status"`
	StudentID int    `json:"student_id"`
	FullName  string `json:"full_name"`
}

// StudentAttendance is one day in a student's attendance history.
type StudentAttendance struct {
	Date   string `json:"date"`
	Status string `json:"status"`
}
