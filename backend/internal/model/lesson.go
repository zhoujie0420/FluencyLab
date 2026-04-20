package model

import "time"

// Lesson represents a single lesson within a course.
type Lesson struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	CourseID     uint      `gorm:"not null;uniqueIndex:idx_course_lesson" json:"course_id"`
	LessonNumber int       `gorm:"not null;uniqueIndex:idx_course_lesson" json:"lesson_number"`
	Title        string    `gorm:"type:varchar(200);not null" json:"title"`
	TextContent  string    `gorm:"type:text;not null" json:"text_content"`
	AudioURL     string    `gorm:"type:varchar(500);not null" json:"audio_url"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`

	// Associations
	Course          Course             `gorm:"foreignKey:CourseID" json:"course,omitempty"`
	Sentences       []LessonSentence   `gorm:"foreignKey:LessonID" json:"sentences,omitempty"`
	Vocabulary      []LessonVocabulary `gorm:"foreignKey:LessonID" json:"vocabulary,omitempty"`
	LearningRecords []LearningRecord   `gorm:"foreignKey:LessonID" json:"learning_records,omitempty"`
	VoiceSessions   []VoiceSession     `gorm:"foreignKey:LessonID" json:"voice_sessions,omitempty"`
}
