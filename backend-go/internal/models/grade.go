package models

// Grade is a score a student received in a subject.
type Grade struct {
	ID          int     `json:"id"`
	Score       float64 `json:"score"`
	Remark      *string `json:"remark"`
	Term        string  `json:"term"`
	SubjectName string  `json:"subject_name"`
}

// AddGradeInput is the data needed to record a score.
type AddGradeInput struct {
	StudentID int
	SubjectID int
	Term      string
	Score     float64
	Remark    *string
}
