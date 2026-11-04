package models

// Class is a school class such as "SS2 Gold".
type Class struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	TeacherName *string `json:"teacher_name"`
}

// Subject is a subject taught in one class.
type Subject struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
