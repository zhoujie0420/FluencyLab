package model

// Course represents a New Concept English volume (1-4).
type Course struct {
	ID              uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Volume          int    `gorm:"uniqueIndex;not null" json:"volume"`
	Title           string `gorm:"type:varchar(200);not null" json:"title"`
	Description     string `gorm:"type:text" json:"description"`
	DifficultyLevel string `gorm:"type:varchar(50);not null" json:"difficulty_level"`
	TotalLessons    int    `gorm:"not null" json:"total_lessons"`

	// Associations
	Lessons []Lesson `gorm:"foreignKey:CourseID" json:"lessons,omitempty"`
}
