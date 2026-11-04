package models

// DashboardStats are the totals shown on the dashboard.
type DashboardStats struct {
	Students        int `json:"students"`
	Classes         int `json:"classes"`
	Announcements   int `json:"announcements"`
	AttendanceToday int `json:"attendance_today"`
}
