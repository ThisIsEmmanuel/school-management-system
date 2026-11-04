package models

// Student is a student's record joined with their login details and class.
type Student struct {
	ID            int     `json:"id"`
	UserID        int     `json:"user_id,omitempty"`
	AdmissionNo   string  `json:"admission_no"`
	DateOfBirth   *string `json:"date_of_birth,omitempty"`
	PhotoURL      *string `json:"photo_url,omitempty"`
	GuardianName  *string `json:"guardian_name,omitempty"`
	GuardianPhone *string `json:"guardian_phone,omitempty"`
	FullName      string  `json:"full_name"`
	Email         string  `json:"email"`
	ClassName     *string `json:"class_name,omitempty"`
	ClassID       *int    `json:"class_id,omitempty"`
}

// CreateStudentInput is the data needed to enrol a student.
type CreateStudentInput struct {
	UserID        int
	ClassID       *int
	AdmissionNo   string
	DateOfBirth   *string
	GuardianName  *string
	GuardianPhone *string
	PhotoURL      *string
}

// UpdateStudentInput is the data an administrator can change on a student.
type UpdateStudentInput struct {
	ClassID       *int
	GuardianName  *string
	GuardianPhone *string
	PhotoURL      *string
}
